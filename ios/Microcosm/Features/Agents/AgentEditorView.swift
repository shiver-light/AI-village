import SwiftUI

struct AgentEditorView: View {
    @ObservedObject var service: EngineService
    @Environment(\.dismiss) private var dismiss

    @State private var draft: CharacterTemplateItem
    private let original: CharacterTemplateItem

    @State private var showAdvancedPsych = false
    @State private var showDiscardAlert = false
    @State private var isSaving = false
    @State private var saveError: String?

    init(service: EngineService, profile: CharacterTemplateItem) {
        self.service = service
        self.original = profile
        _draft = State(initialValue: profile)
    }

    private var hasUnsavedChanges: Bool {
        draft != original
    }

    var body: some View {
        Form {
            if let saveError {
                Section {
                    Label(saveError, systemImage: "exclamationmark.triangle.fill")
                        .foregroundStyle(.red)
                        .font(.caption)
                }
            }

            Section("1. 基础信息 (Identity)") {
                TextField("姓名", text: $draft.name)
                Stepper("年龄：\(draft.age)（>=18）", value: $draft.age, in: 18...100)
                TextField("职业", text: $draft.occupation)
                TextField("性别", text: Binding(
                    get: { draft.gender ?? "Female" },
                    set: { draft.gender = $0 }
                ))
                TextField("个人描述", text: Binding(
                    get: { draft.bio ?? "" },
                    set: { draft.bio = $0 }
                ), axis: .vertical)
            }

            Section("2. 人格特质与预设 (Personality)") {
                Picker("应用预设", selection: Binding(
                    get: { draft.preset_id ?? "balanced" },
                    set: { pid in
                        draft.preset_id = pid
                        if let pr = service.agentPresets.first(where: { $0.id == pid }) {
                            draft.personality = pr.personality
                        }
                    }
                )) {
                    ForEach(service.agentPresets) { p in
                        Text("\(p.chinese_name) (\(p.name))").tag(p.id)
                    }
                }

                traitSlider("Openness · 开放性", value: Binding(
                    get: { draft.personality?.openness ?? 0.55 },
                    set: { ensurePersonality(); draft.personality?.openness = $0 }
                ))
                traitSlider("Conscientiousness · 尽责性", value: Binding(
                    get: { draft.personality?.conscientiousness ?? 0.60 },
                    set: { ensurePersonality(); draft.personality?.conscientiousness = $0 }
                ))
                traitSlider("Extraversion · 外向性", value: Binding(
                    get: { draft.personality?.extraversion ?? 0.55 },
                    set: { ensurePersonality(); draft.personality?.extraversion = $0 }
                ))
                traitSlider("Agreeableness · 宜人性", value: Binding(
                    get: { draft.personality?.agreeableness ?? 0.60 },
                    set: { ensurePersonality(); draft.personality?.agreeableness = $0 }
                ))
                traitSlider("Neuroticism · 神经质", value: Binding(
                    get: { draft.personality?.neuroticism ?? 0.40 },
                    set: { ensurePersonality(); draft.personality?.neuroticism = $0 }
                ))
                traitSlider("Empathy · 共情能力", value: Binding(
                    get: { draft.personality?.empathy ?? 0.62 },
                    set: { ensurePersonality(); draft.personality?.empathy = $0 }
                ))
                traitSlider("Independence · 独立性", value: Binding(
                    get: { draft.personality?.independence ?? 0.55 },
                    set: { ensurePersonality(); draft.personality?.independence = $0 }
                ))
            }

            Section("3. 性心理特质 (Psychsexual Traits)") {
                DisclosureGroup("配置 SES / SIS1 / SIS2 / AlphaGap", isExpanded: $showAdvancedPsych) {
                    traitSlider("SES (性兴奋敏感度)", value: Binding(
                        get: { draft.psychsexual?.ses ?? 0.60 },
                        set: { ensurePsychSexual(); draft.psychsexual?.ses = $0 }
                    ))
                    traitSlider("SIS1 (表现焦虑抑制)", value: Binding(
                        get: { draft.psychsexual?.sis1 ?? 0.40 },
                        set: { ensurePsychSexual(); draft.psychsexual?.sis1 = $0 }
                    ))
                    traitSlider("SIS2 (现实后果抑制)", value: Binding(
                        get: { draft.psychsexual?.sis2 ?? 0.50 },
                        set: { ensurePsychSexual(); draft.psychsexual?.sis2 = $0 }
                    ))
                    traitSlider("Wet (唤醒转移权重)", value: Binding(
                        get: { draft.psychsexual?.wet ?? 0.35 },
                        set: { ensurePsychSexual(); draft.psychsexual?.wet = $0 }
                    ))
                    traitSlider("AlphaGap (现实失控折价)", value: Binding(
                        get: { draft.psychsexual?.alpha_gap ?? 0.25 },
                        set: { ensurePsychSexual(); draft.psychsexual?.alpha_gap = $0 }
                    ), maxVal: 1.5)

                    Button("恢复 Psychsexual 默认值") {
                        draft.psychsexual = nil
                    }
                    .font(.caption)
                }
            }

            Section("4. 目标与演化 (Goals & Evolution)") {
                Toggle("允许长期心理适应与演化", isOn: Binding(
                    get: { draft.evolution_enabled ?? false },
                    set: { draft.evolution_enabled = $0 }
                ))
                TextField("关系价值观", text: Binding(
                    get: { draft.relationship_values ?? "" },
                    set: { draft.relationship_values = $0 }
                ))
            }
        }
        .navigationTitle(draft.name.isEmpty ? "新建人物" : draft.name)
        .interactiveDismissDisabled(hasUnsavedChanges)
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
                Button(isSaving ? "保存中..." : "保存") {
                    isSaving = true
                    saveError = nil
                    Task {
                        let ok = await service.saveAgentProfile(draft)
                        isSaving = false
                        if ok {
                            dismiss()
                        } else {
                            saveError = service.lastError ?? "保存失败，请检查输入参数"
                        }
                    }
                }
                .disabled(isSaving)
            }
        }
        .alert("放弃未保存的人物修改？", isPresented: $showDiscardAlert) {
            Button("放弃", role: .destructive) { dismiss() }
            Button("继续编辑", role: .cancel) {}
        }
    }

    private func traitSlider(_ label: String, value: Binding<Double>, maxVal: Double = 1.0) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            HStack {
                Text(label)
                    .font(.caption)
                Spacer()
                Text(String(format: "%.2f", value.wrappedValue))
                    .font(.caption.monospacedDigit())
                    .foregroundStyle(.secondary)
            }
            Slider(value: value, in: 0...maxVal, step: 0.01)
        }
    }

    private func ensurePersonality() {
        if draft.personality == nil {
            draft.personality = service.agentPresets.first?.personality ?? CharacterPersonalityItem(
                openness: 0.55, conscientiousness: 0.60, extraversion: 0.55,
                agreeableness: 0.60, neuroticism: 0.40, empathy: 0.62
            )
        }
    }

    private func ensurePsychSexual() {
        if draft.psychsexual == nil {
            draft.psychsexual = PsychSexualTraitsItem(
                preset: "balanced", ses: 0.60, sis1: 0.40, sis2: 0.50, wet: 0.35, gamma: 0.15, alpha_gap: 0.25, plasticity: 0.15
            )
        }
    }
}
