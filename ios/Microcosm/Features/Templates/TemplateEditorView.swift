import SwiftUI

struct TemplateEditorView: View {
    @ObservedObject var service: EngineService
    @Environment(\.dismiss) private var dismiss

    @State private var draft: WorldTemplateItem
    private let original: WorldTemplateItem

    @State private var showAdvancedPsych = false
    @State private var validationReport: ValidationReportItem?
    @State private var trialResult: TrialRunResultItem?
    @State private var isRunningTrial = false
    @State private var showDiscardAlert = false

    init(service: EngineService, template: WorldTemplateItem) {
        self.service = service
        self.original = template
        _draft = State(initialValue: template)
    }

    private var hasUnsavedChanges: Bool {
        draft != original
    }

    var body: some View {
        NavigationStack {
            Form {
                // 1. General
                Section("1. 基础配置 (General)") {
                    TextField("模板名称", text: $draft.metadata.name)
                    TextField("模板描述", text: $draft.metadata.description, axis: .vertical)
                    Stepper("默认天数：\(draft.runtime.default_days)（0=不限）", value: $draft.runtime.default_days, in: 0...365)
                }

                // 2. Population
                Section("2. 人口配置 (Population)") {
                    Stepper("人数：\(draft.population.count)", value: $draft.population.count, in: 2...24)
                    Stepper("最小年龄：\(draft.population.min_age)", value: $draft.population.min_age, in: 18...60)
                    Stepper("最大年龄：\(draft.population.max_age)", value: $draft.population.max_age, in: draft.population.min_age...85)
                    Picker("人格策略", selection: $draft.population.personality_mode) {
                        Text("多元均衡 (diverse)").tag("diverse")
                        Text("外向社交 (high_extraversion)").tag("high_extraversion")
                    }
                    Picker("初始关系", selection: $draft.initial_state.relationship_mode) {
                        Text("互不相识 (strangers)").tag("strangers")
                        Text("部分相识 (partial_acquaintance)").tag("partial_acquaintance")
                    }
                }

                // 3. Environment
                Section("3. 环境与场所 (Environment)") {
                    Picker("环境边界", selection: Binding(
                        get: { draft.environment?.enclosure ?? "closed" },
                        set: { val in
                            ensureEnv()
                            draft.environment?.enclosure = val
                        }
                    )) {
                        Text("开放 (open)").tag("open")
                        Text("封闭 (closed)").tag("closed")
                    }

                    if let locs = draft.environment?.locations {
                        ForEach(locs.indices, id: \.self) { idx in
                            VStack(alignment: .leading, spacing: 4) {
                                TextField("场所名称", text: Binding(
                                    get: { draft.environment?.locations[idx].name ?? "" },
                                    set: { draft.environment?.locations[idx].name = $0 }
                                ))
                                .font(.subheadline)
                                HStack {
                                    Text("容量: \(draft.environment?.locations[idx].capacity ?? 2)")
                                        .font(.caption)
                                    Stepper("", value: Binding(
                                        get: { draft.environment?.locations[idx].capacity ?? 2 },
                                        set: { draft.environment?.locations[idx].capacity = $0 }
                                    ), in: 1...24)
                                    .labelsHidden()
                                    Spacer()
                                    Text(String(format: "私密 %.2f", draft.environment?.locations[idx].privacy ?? 0.5))
                                        .font(.caption)
                                }
                                Slider(value: Binding(
                                    get: { draft.environment?.locations[idx].privacy ?? 0.5 },
                                    set: { draft.environment?.locations[idx].privacy = $0 }
                                ), in: 0...1, step: 0.05)
                            }
                        }
                        .onDelete { offsets in
                            draft.environment?.locations.remove(atOffsets: offsets)
                        }
                        .onMove { from, to in
                            draft.environment?.locations.move(fromOffsets: from, toOffset: to)
                        }
                    }

                    Button("新增逻辑场所") {
                        ensureEnv()
                        let n = (draft.environment?.locations.count ?? 0) + 1
                        draft.environment?.locations.append(
                            WorldTemplateItem.TemplateLocation(
                                id: "loc_\(n)", name: "新场所 \(n)", type: "social",
                                capacity: 6, privacy: 0.40, accessible: true,
                                allowed_activities: ["socialize"], available_resources: nil, connected_to: nil
                            )
                        )
                    }
                }

                // 4. Scenario Rules
                Section("4. 场景规则 (Scenario Rules)") {
                    Picker("日程模式", selection: $draft.scenario_rules.daily_schedule_mode) {
                        Text("标准作息 (standard)").tag("standard")
                        Text("灵活日程 (flexible)").tag("flexible")
                        Text("实验室 (lab)").tag("lab")
                    }
                    Picker("结束条件", selection: $draft.scenario_rules.end_condition) {
                        Text("无限制 (none)").tag("none")
                        Text("固定天数 (fixed_days)").tag("fixed_days")
                    }
                    if draft.scenario_rules.end_condition == "fixed_days" {
                        Stepper("最大天数：\(draft.scenario_rules.max_days)", value: $draft.scenario_rules.max_days, in: 1...365)
                    }
                    Toggle("允许自由组队", isOn: Binding(
                        get: { draft.scenario_rules.free_grouping ?? true },
                        set: { draft.scenario_rules.free_grouping = $0 }
                    ))
                }

                // 5. Motivation
                Section("5. 动机模块 (Motivation)") {
                    TextField("Preset", text: $draft.motivation.preset)
                    Picker("Psychsexual 模式", selection: $draft.motivation.psychsexual_mode) {
                        Text("关闭 (off)").tag("off")
                        Text("影子观察 (shadow)").tag("shadow")
                        Text("参与竞争 (active)").tag("active")
                    }
                    VStack(alignment: .leading) {
                        Text(String(format: "Psychsexual 竞争权重 (active_drive_weight): %.2f [0.00–1.00]", draft.motivation.psychsexual_active_weight))
                            .font(.caption)
                        Slider(value: $draft.motivation.psychsexual_active_weight, in: 0...1, step: 0.05)
                    }
                }

                // 6. Psychology & Evolution
                Section("6. 心理与演化 (Psychology & Evolution)") {
                    Toggle("开启长期心理演化 (evolution_enabled)", isOn: Binding(
                        get: { draft.evolution?.evolution_enabled ?? false },
                        set: { val in
                            ensurePsychEvo()
                            draft.evolution?.evolution_enabled = val
                        }
                    ))
                    DisclosureGroup("高级心理开关 (Advanced Parameters)", isExpanded: $showAdvancedPsych) {
                        Toggle("AttractionEnabled（多维吸引图谱，默认 true）", isOn: Binding(
                            get: { draft.psychology?.attraction_enabled ?? true },
                            set: { ensurePsychEvo(); draft.psychology?.attraction_enabled = $0 }
                        ))
                        Toggle("MetacognitionEnabled（元认知与自我欺骗，默认 true）", isOn: Binding(
                            get: { draft.psychology?.metacognition_enabled ?? true },
                            set: { ensurePsychEvo(); draft.psychology?.metacognition_enabled = $0 }
                        ))
                        Toggle("ConsentEnabled（自主意愿与个人边界，默认 true）", isOn: Binding(
                            get: { draft.psychology?.consent_enabled ?? true },
                            set: { ensurePsychEvo(); draft.psychology?.consent_enabled = $0 }
                        ))
                        Button("恢复心理参数默认值") {
                            draft.psychology = WorldTemplateItem.TemplatePsychology(
                                dual_control_enabled: true, attraction_enabled: true,
                                metacognition_enabled: true, courtship_enabled: true,
                                intimacy_enabled: true, consent_enabled: true
                            )
                            draft.evolution = WorldTemplateItem.TemplateEvolution(
                                evolution_enabled: false, individual_adaptation: false,
                                directional_adaptation: false, coupled_evolution: false, shame_mode: false
                            )
                        }
                        .font(.caption)
                    }
                }

                // 7. Runtime
                Section("7. 运行配置 (Runtime)") {
                    Picker("默认倍率", selection: $draft.runtime.time_scale) {
                        Text("10x").tag(10.0)
                        Text("60x").tag(60.0)
                        Text("120x").tag(120.0)
                    }
                    Stepper(String(format: "仿真步长：%.0fs", draft.runtime.step_seconds), value: $draft.runtime.step_seconds, in: 1...60, step: 1)
                }

                // Validation & 1-Day Trial Run
                Section("校验与 1 天试运行") {
                    Button("校验模板配置 (Go Validator)") {
                        Task {
                            validationReport = await service.validateTemplate(draft)
                        }
                    }
                    if let rep = validationReport {
                        Text(rep.valid ? "校验通过" : "存在配置错误，无法保存或运行")
                            .font(.subheadline)
                            .foregroundStyle(rep.valid ? MicrocosmTheme.sageAccent : .red)
                        ForEach(rep.errors) { e in
                            Text("错误 [\(e.field)]: \(e.message)")
                                .font(.caption)
                                .foregroundStyle(.red)
                        }
                        ForEach(rep.warnings) { w in
                            Text("提示 [\(w.field)]: \(w.message)")
                                .font(.caption)
                                .foregroundStyle(.orange)
                        }
                    }

                    Button(isRunningTrial ? "正在执行 1 天隔离试运行..." : "试运行 1 天 (Trial Run)") {
                        isRunningTrial = true
                        Task {
                            trialResult = await service.trialRunTemplate(draft)
                            isRunningTrial = false
                        }
                    }
                    .disabled(isRunningTrial)

                    if let tr = trialResult {
                        VStack(alignment: .leading, spacing: 4) {
                            Text(tr.initialized ? "试运行成功" : "试运行失败: \(tr.error ?? "")")
                                .font(.subheadline)
                                .foregroundStyle(tr.initialized && tr.invariant_violations == 0 ? MicrocosmTheme.sageAccent : .red)
                            Text("活跃人物: \(tr.agents_active)/\(tr.population) | 事件: \(tr.event_count) | 违规: \(tr.invariant_violations)")
                                .font(.caption)
                            Text(String(format: "耗时: %.1f ms | 访问场所: %@", tr.elapsed_ms, (tr.locations_visited ?? []).joined(separator: ", ")))
                                .font(.caption2)
                                .foregroundStyle(.secondary)
                        }
                    }
                }
            }
            .navigationTitle("编辑模板 v\(draft.metadata.version)")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") {
                        if hasUnsavedChanges {
                            showDiscardAlert = true
                        } else {
                            dismiss()
                        }
                    }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("保存") {
                        Task {
                            if await service.saveCustomTemplate(draft) {
                                dismiss()
                            } else {
                                validationReport = await service.validateTemplate(draft)
                            }
                        }
                    }
                }
            }
            .alert("放弃未保存的修改？", isPresented: $showDiscardAlert) {
                Button("放弃", role: .destructive) { dismiss() }
                Button("继续编辑", role: .cancel) {}
            }
        }
    }

    private func ensureEnv() {
        if draft.environment == nil {
            draft.environment = WorldTemplateItem.TemplateEnv(
                map_id: "custom", map_file: "configs/map.json", enclosure: "closed", locations: []
            )
        }
    }

    private func ensurePsychEvo() {
        if draft.psychology == nil {
            draft.psychology = WorldTemplateItem.TemplatePsychology(
                dual_control_enabled: true, attraction_enabled: true,
                metacognition_enabled: true, courtship_enabled: true,
                intimacy_enabled: true, consent_enabled: true
            )
        }
        if draft.evolution == nil {
            draft.evolution = WorldTemplateItem.TemplateEvolution(
                evolution_enabled: false, individual_adaptation: false,
                directional_adaptation: false, coupled_evolution: false, shame_mode: false
            )
        }
    }
}
