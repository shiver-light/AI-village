import SwiftUI

struct SocialNetworkView: View {
    @ObservedObject var service: EngineService
    @State private var layer: String = "familiarity"
    @State private var minThreshold: Double = 0.0
    @State private var networkData: [String: Any]?
    @State private var selectedAgentID: String?
    @State private var dyadicPair: (String, String)?

    private let layers = [
        ("familiarity", "熟悉度"),
        ("trust", "信任"),
        ("friendship", "友谊/好感"),
        ("romantic", "浪漫吸引"),
        ("sexual", "性吸引"),
        ("conflict", "冲突"),
    ]

    var body: some View {
        VStack(spacing: 8) {
            HStack {
                Picker("关系图层", selection: $layer) {
                    ForEach(layers, id: \.0) { item in
                        Text(item.1).tag(item.0)
                    }
                }
                Spacer()
                Text(String(format: "阈值 >= %.1f", minThreshold))
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
            .padding(.horizontal)

            Slider(value: $minThreshold, in: 0...50, step: 1)
                .padding(.horizontal)

            Text("关系图谱节点距离仅用于拓扑展示，不代表地图空间位置。")
                .font(.caption2)
                .foregroundStyle(.secondary)

            // Interactive circular network canvas
            GeometryReader { geo in
                let nodes = (networkData?["nodes"] as? [[String: Any]]) ?? []
                let edges = (networkData?["edges"] as? [[String: Any]]) ?? []
                let center = CGPoint(x: geo.size.width / 2, y: geo.size.height / 2)
                let radius = min(geo.size.width, geo.size.height) * 0.36

                ZStack {
                    Canvas { ctx, _ in
                        var posMap: [String: CGPoint] = [:]
                        for (idx, n) in nodes.enumerated() {
                            guard let nid = n["id"] as? String else { continue }
                            let angle = (Double(idx) / Double(max(1, nodes.count))) * 2 * .pi - .pi / 2
                            posMap[nid] = CGPoint(
                                x: center.x + CGFloat(cos(angle)) * radius,
                                y: center.y + CGFloat(sin(angle)) * radius
                            )
                        }
                        for e in edges {
                            guard let src = e["source"] as? String,
                                  let dst = e["target"] as? String,
                                  let p1 = posMap[src],
                                  let p2 = posMap[dst] else { continue }
                            let w = max(1.0, min(5.0, (e["weight"] as? Double ?? 1.0) / 15.0))
                            var path = Path()
                            path.move(to: p1)
                            path.addLine(to: p2)
                            ctx.stroke(path, with: .color(edgeColor(layer).opacity(0.65)), lineWidth: w)
                        }
                    }

                    ForEach(nodes.indices, id: \.self) { idx in
                        let n = nodes[idx]
                        let nid = (n["id"] as? String) ?? ""
                        let name = (n["name"] as? String) ?? nid
                        let angle = (Double(idx) / Double(max(1, nodes.count))) * 2 * .pi - .pi / 2
                        let pt = CGPoint(
                            x: center.x + CGFloat(cos(angle)) * radius,
                            y: center.y + CGFloat(sin(angle)) * radius
                        )
                        Button {
                            if let first = selectedAgentID, first != nid {
                                dyadicPair = (first, nid)
                                selectedAgentID = nil
                            } else {
                                selectedAgentID = nid
                            }
                        } label: {
                            VStack(spacing: 2) {
                                Circle()
                                    .fill(selectedAgentID == nid ? MicrocosmTheme.warmSand : MicrocosmTheme.sageAccent)
                                    .frame(width: 28, height: 28)
                                Text(name)
                                    .font(.caption2)
                                    .foregroundStyle(.primary)
                            }
                        }
                        .position(pt)
                    }
                }
            }
            .frame(minHeight: 280)

            if let sel = selectedAgentID {
                NavigationLink("打开 \(sel) 心理观察面板") {
                    AgentInspectorView(service: service, agentID: sel)
                }
                .font(.caption)
                .padding(.bottom, 6)
            }
        }
        .navigationTitle("社会关系网络")
        .task { await reload() }
        .onChange(of: layer) { _ in Task { await reload() } }
        .onChange(of: minThreshold) { _ in Task { await reload() } }
        .sheet(isPresented: Binding(
            get: { dyadicPair != nil },
            set: { if !$0 { dyadicPair = nil } }
        )) {
            if let pair = dyadicPair {
                DyadicRelationshipView(service: service, agentA: pair.0, agentB: pair.1)
            }
        }
    }

    private func reload() async {
        networkData = await service.fetchSocialNetworkJSON(layer: layer, minThreshold: minThreshold)
    }

    private func edgeColor(_ l: String) -> Color {
        switch l {
        case "romantic", "sexual": return .pink
        case "conflict": return .orange
        case "trust": return .blue
        default: return MicrocosmTheme.sageAccent
        }
    }
}

struct DyadicRelationshipView: View {
    @ObservedObject var service: EngineService
    let agentA: String
    let agentB: String

    @State private var data: [String: Any]?

    var body: some View {
        NavigationStack {
            List {
                if let d = data {
                    Section("非对称关系对照 (A → B vs B → A)") {
                        if let relAB = d["rel_ab"] as? [String: Any],
                           let relBA = d["rel_ba"] as? [String: Any] {
                            HStack {
                                VStack(alignment: .leading, spacing: 4) {
                                    Text("\(agentA) → \(agentB)").font(.caption.bold())
                                    Text(String(format: "熟悉: %.1f", relAB["familiarity"] as? Double ?? 0)).font(.caption2)
                                    Text(String(format: "信任: %.1f", relAB["trust"] as? Double ?? 0)).font(.caption2)
                                    Text(String(format: "好感: %.1f", relAB["affection"] as? Double ?? 0)).font(.caption2)
                                }
                                Spacer()
                                VStack(alignment: .trailing, spacing: 4) {
                                    Text("\(agentB) → \(agentA)").font(.caption.bold())
                                    Text(String(format: "熟悉: %.1f", relBA["familiarity"] as? Double ?? 0)).font(.caption2)
                                    Text(String(format: "信任: %.1f", relBA["trust"] as? Double ?? 0)).font(.caption2)
                                    Text(String(format: "好感: %.1f", relBA["affection"] as? Double ?? 0)).font(.caption2)
                                }
                            }
                        }
                        LabeledContent("信任不对称差 (ΔTrust)", value: String(format: "%.2f", d["trust_asymmetry"] as? Double ?? 0))
                        LabeledContent("好感不对称差 (ΔAffection)", value: String(format: "%.2f", d["affection_asymmetry"] as? Double ?? 0))
                    }

                    Section("Psychsexual 单边评估") {
                        Text("A→B: \(describePS(d["psychsexual_ab"] as? [String: Any]))").font(.caption)
                        Text("B→A: \(describePS(d["psychsexual_ba"] as? [String: Any]))").font(.caption)
                    }
                } else {
                    ProgressView("正在加载双人关系...")
                }
            }
            .navigationTitle("\(agentA) ↔ \(agentB)")
            .task {
                data = await service.fetchDyadicComparisonJSON(agentA: agentA, agentB: agentB)
            }
        }
    }

    private func describePS(_ ev: [String: Any]?) -> String {
        guard let ev else { return "暂无评估" }
        return String(format: "意图=%@, UFan=%.3f, UAct=%.3f, 阻断=%@",
            "\(ev["intent"] ?? "-")", ev["u_fan"] as? Double ?? 0, ev["u_act"] as? Double ?? 0, "\(ev["block_reason"] ?? "None")")
    }
}
