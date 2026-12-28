import SwiftUI
import SpriteKit

enum ObservationMode: String, CaseIterable, Identifiable {
    case map = "地图"
    case locations = "场所"
    case timeline = "纪事与时间线"
    var id: String { rawValue }
}

struct WorldObservationView: View {
    @ObservedObject var service: EngineService
    @Environment(\.scenePhase) private var scenePhase

    @State private var mode: ObservationMode = .map
    @State private var pureDataMode: Bool = false
    @State private var followAgentID: String?
    @State private var selectedAgent: AgentObservationItem?
    @State private var selectedLocation: LocationDetailItem?
    @State private var categoryFilter: String = "all"
    @State private var chronicleDay: Int = 1
    @State private var scene = WorldMapScene(size: CGSize(width: 900, height: 900))

    var body: some View {
        VStack(spacing: 0) {
            // Top Header
            if let ws = service.worldState {
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(ws.world_name)
                            .font(.headline)
                        Text("第 \(ws.day) 天 · \(ws.date) \(ws.time) · \(ws.weather)")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                    Toggle("纯数据", isOn: $pureDataMode)
                        .labelsHidden()
                    Text(pureDataMode ? "纯数据" : "场景")
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                }
                .padding(.horizontal)
                .padding(.vertical, 8)
                .background(MicrocosmTheme.surfaceSecondary)
            }

            Picker("观察模式", selection: $mode) {
                ForEach(ObservationMode.allCases) { m in
                    Text(m.rawValue).tag(m)
                }
            }
            .pickerStyle(.segmented)
            .padding(.horizontal)
            .padding(.vertical, 6)

            // Center Content
            Group {
                switch mode {
                case .map:
                    if pureDataMode {
                        pureDataAgentList
                    } else {
                        mapContent
                    }
                case .locations:
                    locationsContent
                case .timeline:
                    timelineAndChronicleContent
                }
            }

            // Bottom Controls & Latest Event
            if let ws = service.worldState {
                VStack(spacing: 6) {
                    if let ev = service.activeEvents.last {
                        Text("最新: \(ev.summary)")
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                    }
                    HStack(spacing: 10) {
                        Button(ws.paused ? "继续" : "暂停") {
                            service.togglePause()
                        }
                        .buttonStyle(.bordered)
                        Button("+1 小时") {
                            service.advanceActiveWorld(seconds: 3600)
                        }
                        .buttonStyle(.borderedProminent)
                        .tint(MicrocosmTheme.sageAccent)
                        .disabled(service.isComputing || ws.paused)
                        Button("+1 天") {
                            service.advanceActiveWorld(seconds: 86400)
                        }
                        .buttonStyle(.bordered)
                        .disabled(service.isComputing || ws.paused)
                    }
                }
                .padding(8)
                .frame(maxWidth: .infinity)
                .background(MicrocosmTheme.surfaceSecondary)
            }
        }
        .navigationTitle("世界观察")
        .navigationBarTitleDisplayMode(.inline)
        .onAppear {
            scene.scaleMode = .resizeFill
            scene.onSelectAgent = { aid in
                selectedAgent = service.agentObservations.first(where: { $0.id == aid })
            }
            scene.onSelectLocation = { lid in
                selectedLocation = service.locationDetails.first(where: { $0.id == lid })
            }
            syncScene()
            if let d = service.worldState?.day { chronicleDay = d }
        }
        .onChange(of: service.agentObservations) { _ in syncScene() }
        .onChange(of: followAgentID) { _ in syncScene() }
        .onChange(of: pureDataMode) { _ in syncScene() }
        .onChange(of: scenePhase) { phase in
            scene.isPaused = (phase != .active || pureDataMode || mode != .map)
        }
        .sheet(item: $selectedAgent) { ag in
            AgentObservationSheet(service: service, agent: ag, isFollowing: followAgentID == ag.id) {
                followAgentID = (followAgentID == ag.id) ? nil : ag.id
            }
        }
        .sheet(item: $selectedLocation) { loc in
            LocationDetailSheet(location: loc)
        }
    }

    private var mapContent: some View {
        ZStack(alignment: .topTrailing) {
            SpriteView(scene: scene, isPaused: pureDataMode || mode != .map || scenePhase != .active || service.isComputing)
                .gesture(DragGesture().onChanged { val in
                    scene.panBy(delta: CGSize(width: val.translation.width * 0.15, height: val.translation.height * 0.15))
                })
                .gesture(MagnificationGesture().onChanged { scale in
                    scene.zoomBy(factor: scale > 1 ? 1.03 : 0.97)
                })

            VStack(spacing: 6) {
                Menu {
                    Button("全景（不跟随）") { followAgentID = nil }
                    ForEach(service.agentObservations) { ag in
                        Button("跟随: \(ag.name)") { followAgentID = ag.id }
                    }
                } label: {
                    Label(followAgentID == nil ? "跟随" : "已跟随", systemImage: "scope")
                        .font(.caption)
                        .padding(6)
                        .background(.ultraThinMaterial)
                        .cornerRadius(8)
                }
            }
            .padding(10)
        }
    }

    private var pureDataAgentList: some View {
        List(service.agentObservations) { ag in
            Button {
                selectedAgent = ag
            } label: {
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("\(ag.name) · \(ag.occupation)")
                            .font(.subheadline)
                        Text("行为: \(ag.action_type) (\(ag.behavior_visual)) · 坐标 (\(Int(ag.x)), \(Int(ag.y)))")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                    Text(ag.dominant_emotion)
                        .font(.caption2)
                        .foregroundStyle(MicrocosmTheme.sageAccent)
                }
            }
        }
    }

    private var locationsContent: some View {
        List(service.locationDetails) { loc in
            Button {
                selectedLocation = loc
            } label: {
                VStack(alignment: .leading, spacing: 4) {
                    HStack {
                        Text(loc.name)
                            .font(.headline)
                        Spacer()
                        Text("\((loc.occupants ?? []).count)/\(loc.capacity)")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    Text("类型: \(loc.type) · 私密性: \(String(format: "%.0f%%", loc.privacy * 100))")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                    if let occ = loc.occupants, !occ.isEmpty {
                        Text("当前居民: \(occ.joined(separator: "、"))")
                            .font(.caption2)
                            .foregroundStyle(MicrocosmTheme.sageAccent)
                    }
                }
            }
        }
    }

    private var timelineAndChronicleContent: some View {
        List {
            if let ch = service.dailyChronicle {
                Section("每日纪事 · 第 \(ch.day) 天（规则化真实事件摘要，共 \(ch.total_events) 条）") {
                    Stepper("查看第 \(chronicleDay) 天", value: $chronicleDay, in: 1...max(1, service.worldState?.day ?? 1))
                        .onChange(of: chronicleDay) { d in
                            Task { await service.loadChronicle(day: d) }
                        }
                    if let rels = ch.relationship_notes, !rels.isEmpty {
                        ForEach(rels, id: \.self) { note in
                            Text("关系: \(note)").font(.caption)
                        }
                    }
                    if let confs = ch.conflict_notes, !confs.isEmpty {
                        ForEach(confs, id: \.self) { note in
                            Text("冲突/修复: \(note)").font(.caption)
                        }
                    }
                    if let hi = ch.highlights, !hi.isEmpty {
                        ForEach(hi, id: \.self) { note in
                            Text(note).font(.caption2).foregroundStyle(.secondary)
                        }
                    }
                }
            }

            Section("世界事件时间线") {
                Picker("事件分类", selection: $categoryFilter) {
                    Text("全部").tag("all")
                    Text("社交互动").tag("social")
                    Text("关系变化").tag("relationship")
                    Text("浪漫事件").tag("romantic")
                    Text("冲突修复").tag("conflict")
                    Text("个人成长").tag("growth")
                    Text("群体活动").tag("group")
                    Text("日常/世界").tag("daily")
                }
                .onChange(of: categoryFilter) { cat in
                    Task { await service.loadTimelineEvents(offset: 0, limit: 40, actor: "", location: "", category: cat) }
                }

                ForEach(service.timelineEvents) { ev in
                    VStack(alignment: .leading, spacing: 2) {
                        Text(ev.summary)
                            .font(.subheadline)
                        Text("#\(ev.sequence) · \(ev.event_type) · \(ev.world_time)s")
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                    }
                }

                Button("加载更多历史事件") {
                    let offset = service.timelineEvents.count
                    Task { await service.loadTimelineEvents(offset: offset, limit: 40, actor: "", location: "", category: categoryFilter) }
                }
            }
        }
    }

    private func syncScene() {
        guard let layout = service.mapLayout else { return }
        scene.updateScene(layout: layout, agents: service.agentObservations, followID: followAgentID, reduceAnimation: pureDataMode)
    }
}

private struct AgentObservationSheet: View {
    @ObservedObject var service: EngineService
    let agent: AgentObservationItem
    let isFollowing: Bool
    let onToggleFollow: () -> Void

    var body: some View {
        NavigationStack {
            List {
                Section("人物状态") {
                    LabeledContent("姓名", value: "\(agent.name) (\(agent.age)岁)")
                    LabeledContent("职业", value: agent.occupation)
                    LabeledContent("当前行为", value: "\(agent.action_type) [\(agent.behavior_visual)]")
                    LabeledContent("主导情绪", value: agent.dominant_emotion)
                    LabeledContent("位置", value: agent.indoors ? "室内 (\(agent.building_id))" : "户外 (\(Int(agent.x)), \(Int(agent.y)))")
                }
                Section {
                    NavigationLink("打开完整心理观察面板 (Mind Inspector)") {
                        AgentInspectorView(service: service, agentID: agent.id)
                    }
                    Button(isFollowing ? "取消跟随" : "在地图中跟随该人物") {
                        onToggleFollow()
                    }
                }
            }
            .navigationTitle(agent.name)
        }
    }
}

private struct LocationDetailSheet: View {
    let location: LocationDetailItem

    var body: some View {
        NavigationStack {
            List {
                Section("场所信息") {
                    LabeledContent("名称", value: location.name)
                    LabeledContent("类型", value: location.type)
                    LabeledContent("容量", value: "\((location.occupants ?? []).count) / \(location.capacity)")
                    LabeledContent("私密性", value: String(format: "%.0f%%", location.privacy * 100))
                }
                Section("当前居民") {
                    if let occ = location.occupants, !occ.isEmpty {
                        ForEach(occ, id: \.self) { name in Text(name) }
                    } else {
                        Text("当前无人").foregroundStyle(.secondary)
                    }
                }
                Section("近期场所事件") {
                    if let evs = location.recent_events, !evs.isEmpty {
                        ForEach(evs, id: \.self) { e in Text(e).font(.caption) }
                    } else {
                        Text("暂无记录").foregroundStyle(.secondary)
                    }
                }
            }
            .navigationTitle(location.name)
        }
    }
}
