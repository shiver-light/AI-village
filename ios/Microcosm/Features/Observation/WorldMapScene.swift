import SpriteKit
import SwiftUI

final class WorldMapScene: SKScene {
    var onSelectAgent: ((String) -> Void)?
    var onSelectLocation: ((String) -> Void)?

    private let worldLayer = SKNode()
    private let terrainLayer = SKNode()
    private let buildingLayer = SKNode()
    private let agentLayer = SKNode()
    private let lightingOverlay = SKSpriteNode()
    private let cameraNode = SKCameraNode()

    private var agentNodes: [String: SKNode] = [:]
    private var tileSize: CGFloat = 14.0
    private var mapWidth: Int = 64
    private var mapHeight: Int = 64
    private var builtMapID: String = ""
    private var followAgentID: String?
    private var animationsEnabled: Bool = true

    override func didMove(to view: SKView) {
        backgroundColor = UIColor(red: 0.90, green: 0.92, blue: 0.89, alpha: 1.0)
        if worldLayer.parent == nil {
            addChild(worldLayer)
            worldLayer.addChild(terrainLayer)
            worldLayer.addChild(buildingLayer)
            worldLayer.addChild(agentLayer)

            lightingOverlay.size = CGSize(width: 2400, height: 2400)
            lightingOverlay.position = CGPoint(x: 450, y: 450)
            lightingOverlay.zPosition = 50
            lightingOverlay.colorBlendFactor = 1.0
            worldLayer.addChild(lightingOverlay)

            camera = cameraNode
            addChild(cameraNode)
            cameraNode.position = CGPoint(x: CGFloat(mapWidth) * tileSize / 2, y: CGFloat(mapHeight) * tileSize / 2)
            cameraNode.setScale(1.15)
        }
    }

    func updateScene(layout: MapLayoutItem, agents: [AgentObservationItem], followID: String?, reduceAnimation: Bool) {
        self.followAgentID = followID
        self.animationsEnabled = !reduceAnimation
        self.mapWidth = max(16, layout.width)
        self.mapHeight = max(16, layout.height)

        let key = "\(layout.world_id)_\(layout.template)"
        if builtMapID != key {
            builtMapID = key
            rebuildEnvironment(layout: layout)
        }
        updateLighting(phase: layout.phase, weather: layout.weather)
        updateAgents(agents)
    }

    func panBy(delta: CGSize) {
        let scale = cameraNode.xScale
        cameraNode.position.x -= delta.width * scale
        cameraNode.position.y += delta.height * scale
    }

    func zoomBy(factor: CGFloat) {
        let next = max(0.45, min(2.6, cameraNode.xScale / factor))
        cameraNode.setScale(next)
    }

    private func rebuildEnvironment(layout: MapLayoutItem) {
        terrainLayer.removeAllChildren()
        buildingLayer.removeAllChildren()

        let w = CGFloat(layout.width) * tileSize
        let h = CGFloat(layout.height) * tileSize

        // Template-specific low-saturation illustration palette
        let terrainColor: UIColor
        let accentColor: UIColor
        switch layout.template {
        case "island":
            terrainColor = UIColor(red: 0.87, green: 0.85, blue: 0.77, alpha: 1.0)
            accentColor = UIColor(red: 0.64, green: 0.78, blue: 0.79, alpha: 0.6)
        case "coliving":
            terrainColor = UIColor(red: 0.88, green: 0.86, blue: 0.83, alpha: 1.0)
            accentColor = UIColor(red: 0.76, green: 0.71, blue: 0.65, alpha: 0.5)
        case "psych_lab":
            terrainColor = UIColor(red: 0.90, green: 0.91, blue: 0.92, alpha: 1.0)
            accentColor = UIColor(red: 0.75, green: 0.79, blue: 0.82, alpha: 0.5)
        default: // village
            terrainColor = UIColor(red: 0.84, green: 0.88, blue: 0.82, alpha: 1.0)
            accentColor = UIColor(red: 0.66, green: 0.76, blue: 0.78, alpha: 0.55)
        }

        let ground = SKSpriteNode(color: terrainColor, size: CGSize(width: w, height: h))
        ground.position = CGPoint(x: w / 2, y: h / 2)
        ground.zPosition = 0
        terrainLayer.addChild(ground)

        // Decorative stream / shore / corridor band
        let band = SKSpriteNode(color: accentColor, size: CGSize(width: w, height: tileSize * 3.5))
        band.position = CGPoint(x: w / 2, y: h * 0.28)
        band.zPosition = 1
        terrainLayer.addChild(band)

        for b in layout.buildings {
            let bw = max(tileSize * 2, CGFloat(b.w) * tileSize)
            let bh = max(tileSize * 2, CGFloat(b.h) * tileSize)
            let bx = CGFloat(b.x) * tileSize + bw / 2
            let by = CGFloat(layout.height - b.y) * tileSize - bh / 2

            let node = SKShapeNode(rectOf: CGSize(width: bw, height: bh), cornerRadius: 4)
            node.position = CGPoint(x: bx, y: by)
            node.zPosition = 10
            node.name = "loc:\(b.id)"
            node.fillColor = b.type == "house"
                ? UIColor(red: 0.78, green: 0.72, blue: 0.64, alpha: 0.92)
                : UIColor(red: 0.64, green: 0.71, blue: 0.68, alpha: 0.94)
            node.strokeColor = UIColor(white: 0.35, alpha: 0.5)
            node.lineWidth = 1.2

            let lbl = SKLabelNode(text: b.name)
            lbl.fontSize = 9
            lbl.fontName = "PingFangSC-Medium"
            lbl.fontColor = UIColor(white: 0.18, alpha: 0.9)
            lbl.verticalAlignmentMode = .center
            lbl.name = "loc:\(b.id)"
            node.addChild(lbl)
            buildingLayer.addChild(node)
        }
    }

    private func updateLighting(phase: String, weather: String) {
        switch phase {
        case "night":
            lightingOverlay.color = UIColor(red: 0.08, green: 0.12, blue: 0.22, alpha: 0.36)
        case "dusk":
            lightingOverlay.color = UIColor(red: 0.55, green: 0.38, blue: 0.25, alpha: 0.16)
        case "dawn":
            lightingOverlay.color = UIColor(red: 0.85, green: 0.75, blue: 0.62, alpha: 0.10)
        default:
            lightingOverlay.color = UIColor.clear
        }
        if weather == "rain" {
            lightingOverlay.color = UIColor(red: 0.25, green: 0.32, blue: 0.38, alpha: 0.20)
        }
    }

    private func updateAgents(_ agents: [AgentObservationItem]) {
        for ag in agents {
            let px = CGFloat(ag.x) * tileSize
            let py = CGFloat(mapHeight - Int(ag.y)) * tileSize
            let targetPos = CGPoint(x: px, y: py)

            let container: SKNode
            if let existing = agentNodes[ag.id] {
                container = existing
                if animationsEnabled {
                    container.removeAction(forKey: "move")
                    container.run(SKAction.move(to: targetPos, duration: 0.35), withKey: "move")
                } else {
                    container.position = targetPos
                }
            } else {
                container = buildCharacterNode(ag)
                container.position = targetPos
                agentLayer.addChild(container)
                agentNodes[ag.id] = container
            }

            if let badge = container.childNode(withName: "badge") as? SKLabelNode {
                badge.text = behaviorIcon(ag.behavior_visual)
            }
            if followAgentID == ag.id {
                cameraNode.position = targetPos
            }
        }
    }

    private func buildCharacterNode(_ ag: AgentObservationItem) -> SKNode {
        let root = SKNode()
        root.zPosition = 25
        root.name = "agent:\(ag.id)"

        let isFemale = ag.gender.lowercased() == "female"
        let bodyColor = UIColor(hexString: ag.appearance.clothing_color)
            ?? (isFemale ? UIColor(red: 0.56, green: 0.48, blue: 0.58, alpha: 1.0) : UIColor(red: 0.39, green: 0.49, blue: 0.47, alpha: 1.0))
        let hairColor = UIColor(hexString: ag.appearance.hair_color) ?? UIColor(white: 0.20, alpha: 1.0)

        // Original stylized silhouette: cloak/torso + head + hair + name + behavior badge
        let body = SKShapeNode(ellipseOf: CGSize(width: 11, height: 14))
        body.fillColor = bodyColor
        body.strokeColor = UIColor(white: 1.0, alpha: 0.7)
        body.lineWidth = 1.0
        body.name = "agent:\(ag.id)"
        root.addChild(body)

        let head = SKShapeNode(circleOfRadius: 4.5)
        head.position = CGPoint(x: 0, y: 8)
        head.fillColor = UIColor(red: 0.94, green: 0.85, blue: 0.78, alpha: 1.0)
        head.strokeColor = hairColor
        head.lineWidth = isFemale ? 1.8 : 1.2
        head.name = "agent:\(ag.id)"
        root.addChild(head)

        let nameLbl = SKLabelNode(text: ag.name)
        nameLbl.fontSize = 8
        nameLbl.fontName = "PingFangSC-Regular"
        nameLbl.fontColor = UIColor(white: 0.12, alpha: 0.95)
        nameLbl.position = CGPoint(x: 0, y: -14)
        nameLbl.name = "agent:\(ag.id)"
        root.addChild(nameLbl)

        let badge = SKLabelNode(text: behaviorIcon(ag.behavior_visual))
        badge.name = "badge"
        badge.fontSize = 9
        badge.position = CGPoint(x: 10, y: 10)
        root.addChild(badge)

        return root
    }

    private func behaviorIcon(_ v: String) -> String {
        switch v {
        case "walking": return "🚶"
        case "sleeping": return "💤"
        case "eating": return "🍚"
        case "working": return "🛠️"
        case "conversation": return "💬"
        case "group": return "👥"
        case "private": return "🔒"
        default: return "🌿"
        }
    }

    override func touchesEnded(_ touches: Set<UITouch>, with event: UIEvent?) {
        guard let touch = touches.first else { return }
        let pt = touch.location(in: self)
        for node in nodes(at: pt) {
            if let name = node.name {
                if name.hasPrefix("agent:") {
                    onSelectAgent?(String(name.dropFirst(6)))
                    return
                }
                if name.hasPrefix("loc:") {
                    onSelectLocation?(String(name.dropFirst(4)))
                    return
                }
            }
        }
    }
}

private extension UIColor {
    convenience init?(hexString: String) {
        let s = hexString.trimmingCharacters(in: CharacterSet.alphanumerics.inverted)
        guard s.count == 6, let val = UInt64(s, radix: 16) else { return nil }
        let r = CGFloat((val >> 16) & 0xFF) / 255.0
        let g = CGFloat((val >> 8) & 0xFF) / 255.0
        let b = CGFloat(val & 0xFF) / 255.0
        self.init(red: r, green: g, blue: b, alpha: 1.0)
    }
}
