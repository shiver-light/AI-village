import SwiftUI

enum InspectorTab: String, CaseIterable, Identifiable {
    case overview = "概览"
    case mind = "心理"
    case motivation = "动机"
    case psychsexual = "性心理"
    case relationships = "关系"
    case memoryTrace = "记忆与因果"
    var id: String { rawValue }
}

struct AgentInspectorView: View {
    @ObservedObject var service: EngineService
    let agentID: String

    @State private var tab: InspectorTab = .overview
    @State private var researchMode: Bool = false
    @State private var payload: [String: Any]?
    @State private var dyadicTargetID: String?

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Toggle("研究观察模式 (Research Observer)", isOn: $researchMode)
                    .font(.caption)
            }
            .padding(.horizontal)
            .padding(.vertical, 6)
            .background(MicrocosmTheme.surfaceSecondary)

            Picker("页签", selection: $tab) {
                ForEach(InspectorTab.allCases) { t in
                    Text(t.rawValue).tag(t)
                }
            }
            .pickerStyle(.segmented)
            .padding(.horizontal, 8)
            .padding(.vertical, 6)

            if let data = payload {
                List {
                    switch tab {
                    case .overview:
                        overviewSection(data)
                    case .mind:
                        mindSection(data)
                    case .motivation:
                        motivationSection(data)
                    case .psychsexual:
                        psychsexualSection(data)
                    case .relationships:
                        relationshipsSection(data)
                    case .memoryTrace:
                        memoryAndTraceSection(data)
                    }
                }
            } else {
                ProgressView("正在加载心理状态...")
                    .frame(maxHeight: .infinity)
            }
        }
        .navigationTitle((payload?["name"] as? String) ?? agentID)
        .task {
            payload = await service.fetchAgentInspectorJSON(agentID: agentID)
        }
        .sheet(item: Binding(
            get: { dyadicTargetID.map { DyadicPairID(a: agentID, b: $0) } },
            set: { dyadicTargetID = $0?.b }
        )) { pair in
            DyadicRelationshipView(service: service, agentA: pair.a, agentB: pair.b)
        }
    }

    @ViewBuilder
    private func overviewSection(_ d: [String: Any]) -> some View {
        Section("当前状态") {
            if let ag = service.agentObservations.first(where: { $0.id == agentID }) {
                LabeledContent("行动", value: "\(ag.action_type) [\(ag.behavior_visual)]")
                LabeledContent("位置", value: ag.indoors ? "室内 (\(ag.building_id))" : "户外 (\(Int(ag.x)), \(Int(ag.y)))")
                LabeledContent("主导情绪", value: ag.dominant_emotion)
            }
            if let needs = d["needs"] as? [String: Any] {
                LabeledContent("饥饿 / 精力 / 社交", value: String(format: "%.2f / %.2f / %.2f",
                    needs["hunger"] as? Double ?? 0,
                    needs["energy"] as? Double ?? 0,
                    needs["social"] as? Double ?? 0))
            }
        }
        if let mems = d["recent_memories"] as? [[String: Any]], !mems.isEmpty {
            Section("近期记忆") {
                ForEach(mems.indices, id: \.self) { i in
                    Text((mems[i]["summary"] as? String) ?? "\(mems[i]["event_id"] ?? "")")
                        .font(.caption)
                }
            }
        }
    }

    @ViewBuilder
    private func mindSection(_ d: [String: Any]) -> some View {
        Section("稳定特质 (Personality Traits)") {
            if let p = d["personality"] as? [String: Any] {
                ForEach(p.keys.sorted(), id: \.self) { k in
                    if let val = p[k] as? Double {
                        LabeledContent(k, value: String(format: "%.2f", val))
                    }
                }
            }
        }
        Section("动态心理状态 (Dynamic State)") {
            if let ps = d["psych_state"] as? [String: Any] {
                if researchMode {
                    Text("包含 SelfConcept / Episodes / Emotional State（原始数据已接入）")
                        .font(.caption)
                    Text("\(ps.keys.sorted().joined(separator: ", "))")
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                } else {
                    Text("处于自主心理演化中；切换研究观察模式可查看完整内部维度。")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
            } else {
                Text("暂无心理状态记录").font(.caption).foregroundStyle(.secondary)
            }
        }
    }

    @ViewBuilder
    private func motivationSection(_ d: [String: Any]) -> some View {
        Section("Motivation Registry 模块状态") {
            if let mods = d["motivation_modules"] as? [[String: Any]] {
                ForEach(mods.indices, id: \.self) { i in
                    let m = mods[i]
                    LabeledContent("\(m["module"] ?? "")", value: "\(m["mode"] ?? "") (w=\(String(format: "%.2f", m["weight"] as? Double ?? 0)))")
                }
            }
        }
        Section("Utility AI 决策分解 (Decision Breakdown)") {
            if let bds = d["decision_breakdown"] as? [[String: Any]], !bds.isEmpty {
                ForEach(bds.indices, id: \.self) { i in
                    let b = bds[i]
                    VStack(alignment: .leading, spacing: 2) {
                        Text("\(b["action_type"] ?? "") → 分数 \(String(format: "%.3f", b["total_score"] as? Double ?? 0))")
                            .font(.subheadline)
                        if researchMode, let reason = b["reason"] as? String {
                            Text(reason).font(.caption2).foregroundStyle(.secondary)
                        }
                    }
                }
            } else {
                Text("当前步无待展示的决策分解记录").font(.caption).foregroundStyle(.secondary)
            }
        }
    }

    @ViewBuilder
    private func psychsexualSection(_ d: [String: Any]) -> some View {
        if let ps = d["psychsexual"] as? [String: Any] {
            Section("运行模式与特质 (Traits)") {
                LabeledContent("集成模式", value: "\(ps["mode"] ?? "off")")
                if let traits = ps["traits"] as? [String: Any] {
                    LabeledContent("SES / SIS1 / SIS2", value: String(format: "%.2f / %.2f / %.2f",
                        traits["ses"] as? Double ?? 0, traits["sis1"] as? Double ?? 0, traits["sis2"] as? Double ?? 0))
                    LabeledContent("Wet / Gamma / AlphaGap", value: String(format: "%.2f / %.2f / %.2f",
                        traits["wet"] as? Double ?? 0, traits["gamma"] as? Double ?? 0, traits["alpha_gap"] as? Double ?? 0))
                }
            }
            if let st = ps["state"] as? [String: Any] {
                Section("动态状态 (Runtime State)") {
                    LabeledContent("APhys / C1 / ECtrl", value: String(format: "%.3f / %.3f / %.2f",
                        st["a_phys"] as? Double ?? 0, st["c1"] as? Double ?? 0, st["e_ctrl"] as? Double ?? 1))
                    LabeledContent("ShameMode", value: "\(st["shame_mode"] ?? "Normal")")
                }
            }
            if researchMode, let evals = ps["target_evaluations"] as? [[String: Any]], !evals.isEmpty {
                Section("对象特定评估 (Directional Target Evals)") {
                    ForEach(evals.indices, id: \.self) { i in
                        let ev = evals[i]
                        VStack(alignment: .leading, spacing: 2) {
                            Text("目标 \(ev["target_id"] ?? "") · 意图 \(ev["intent"] ?? "")")
                                .font(.subheadline)
                            Text(String(format: "UFan %.3f | UAct %.3f | 阻断: %@",
                                ev["u_fan"] as? Double ?? 0, ev["u_act"] as? Double ?? 0, "\(ev["block_reason"] ?? "None")"))
                                .font(.caption2)
                                .foregroundStyle(.secondary)
                        }
                    }
                }
            }
        } else {
            Section {
                Text("当前世界未激活 Psychsexual 运行时或该人物为未成年限制。").font(.caption).foregroundStyle(.secondary)
            }
        }
    }

    @ViewBuilder
    private func relationshipsSection(_ d: [String: Any]) -> some View {
        Section("有向人际关系 (A → Target，点击对照双人)") {
            if let rels = d["directed_relationships"] as? [[String: Any]], !rels.isEmpty {
                ForEach(rels.indices, id: \.self) { i in
                    let r = rels[i]
                    let tid = (r["target_id"] as? String) ?? ""
                    Button {
                        dyadicTargetID = tid
                    } label: {
                        VStack(alignment: .leading, spacing: 3) {
                            Text("\(r["target_name"] ?? tid)")
                                .font(.subheadline)
                            Text(String(format: "熟悉 %.1f | 信任 %.1f | 好感 %.1f | 浪漫 %.2f | 性吸引 %.2f",
                                r["familiarity"] as? Double ?? 0, r["trust"] as? Double ?? 0, r["affection"] as? Double ?? 0,
                                r["romantic_attraction"] as? Double ?? 0, r["sexual_attraction"] as? Double ?? 0))
                                .font(.caption2)
                                .foregroundStyle(.secondary)
                        }
                    }
                }
            } else {
                Text("尚未建立已认识的人际关系").font(.caption).foregroundStyle(.secondary)
            }
        }
    }

    @ViewBuilder
    private func memoryAndTraceSection(_ d: [String: Any]) -> some View {
        Section("行为决策因果链 (Causal Traces)") {
            if let traces = d["causal_traces"] as? [[String: Any]], !traces.isEmpty {
                ForEach(traces.indices, id: \.self) { i in
                    let tr = traces[i]
                    VStack(alignment: .leading, spacing: 2) {
                        Text("\(tr["action"] ?? tr["event_type"] ?? "Decision") · \(tr["world_time"] ?? 0)s")
                            .font(.subheadline)
                        Text("原因: \(tr["reason"] ?? "未记录")")
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                    }
                }
            } else {
                Text("引擎未记录因果链条目（缺失记录不会由 UI 推测）").font(.caption).foregroundStyle(.secondary)
            }
        }
    }
}

private struct DyadicPairID: Identifiable {
    var id: String { "\(a)_\(b)" }
    let a: String
    let b: String
}
