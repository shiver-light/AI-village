import SwiftUI

struct CreateWorldSheet: View {
    @ObservedObject var service: EngineService
    @Environment(\.dismiss) private var dismiss

    var initialTemplateID: String = "village"

    @State private var selectedTemplateID: String = "village"
    @State private var worldName: String = ""
    @State private var useAdvanced: Bool = false
    @State private var population: Int = 12
    @State private var generationMode: String = "random" // "random" | "manual" | "hybrid"
    @State private var selectedIDs: Set<String> = []
    @State private var relationshipMode: String = "strangers"
    @State private var personalityMode: String = "diverse"
    @State private var psychSexualMode: String = "active"
    @State private var timeScale: Double = 60
    @State private var seedText: String = "20261224"
    @State private var isCreating: Bool = false
    @State private var errorMessage: String?

    private var selectedTemplate: WorldTemplateItem? {
        service.templates.first { $0.id == selectedTemplateID }
    }

    private var selectedProfiles: [CharacterTemplateItem] {
        service.agentLibrary.filter { selectedIDs.contains($0.id) }
    }

    private var remainingSlots: Int {
        max(0, population - selectedIDs.count)
    }

    private var validationError: String? {
        if generationMode == "manual" && selectedIDs.count != population {
            return "全手动模式需选择正好 \(population) 名人物（当前已选 \(selectedIDs.count) 名）"
        }
        if generationMode == "hybrid" && selectedIDs.count > population {
            return "混合模式下已选人物数 (\(selectedIDs.count)) 不能超过总人数 (\(population))"
        }
        return nil
    }

    var body: some View {
        NavigationStack {
            Form {
                if let errorMessage {
                    Section {
                        Label(errorMessage, systemImage: "exclamationmark.triangle.fill")
                            .foregroundStyle(.red)
                            .font(.caption)
                    }
                }

                Section("1. 世界模板") {
                    Picker("模板", selection: $selectedTemplateID) {
                        ForEach(service.templates) { tpl in
                            Text(tpl.metadata.name).tag(tpl.id)
                        }
                    }
                    if let tpl = selectedTemplate {
                        Text(tpl.metadata.description)
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                }

                Section("2. 居民配置 (Population Setup)") {
                    TextField("世界名称（留空使用模板名称）", text: $worldName)
                    Stepper("居民人数：\(population)", value: $population, in: 2...24)
                    Picker("生成方式", selection: $generationMode) {
                        Text("全部随机").tag("random")
                        Text("从人物库全选").tag("manual")
                        Text("部分指定 + 随机补足").tag("hybrid")
                    }
                    if generationMode != "random" {
                        NavigationLink {
                            AgentMultiPickerView(
                                library: service.agentLibrary,
                                selectedIDs: $selectedIDs,
                                maxCount: population
                            )
                        } label: {
                            HStack {
                                Text("从人物库选择居民")
                                Spacer()
                                Text("已选 \(selectedIDs.count) / \(population)")
                                    .font(.caption.monospacedDigit())
                                    .foregroundStyle(validationError == nil ? MicrocosmTheme.sageAccent : .red)
                            }
                        }
                        if generationMode == "hybrid" && remainingSlots > 0 {
                            Text("剩余 \(remainingSlots) 个名额将按模板规则随机生成")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                        if !selectedProfiles.isEmpty {
                            ForEach(selectedProfiles) { prof in
                                HStack {
                                    Text(prof.name)
                                        .font(.subheadline)
                                    Text("\(prof.age)岁 · \(prof.occupation)")
                                        .font(.caption)
                                        .foregroundStyle(.secondary)
                                    Spacer()
                                    if let ps = prof.psychsexual?.preset, !ps.isEmpty {
                                        Text(ps)
                                            .font(.caption2)
                                            .foregroundStyle(MicrocosmTheme.sageAccent)
                                    }
                                }
                            }
                        }
                        if let vErr = validationError {
                            Text(vErr)
                                .font(.caption)
                                .foregroundStyle(.red)
                        }
                    }
                }

                Section {
                    Toggle("高级配置 (Advanced Setup)", isOn: $useAdvanced)
                }

                if useAdvanced {
                    Section("人口与关系初始化") {
                        Picker("初始关系", selection: $relationshipMode) {
                            Text("互不相识 (Strangers)").tag("strangers")
                            Text("部分相识 (Partial)").tag("partial_acquaintance")
                        }
                        Picker("人格生成策略", selection: $personalityMode) {
                            Text("多元均衡 (Diverse)").tag("diverse")
                            Text("外向社交 (High Extraversion)").tag("high_extraversion")
                        }
                    }

                    Section("动机与仿真参数") {
                        Picker("Psychsexual 模块", selection: $psychSexualMode) {
                            Text("关闭 (Off)").tag("off")
                            Text("影子观察 (Shadow)").tag("shadow")
                            Text("参与竞争 (Active)").tag("active")
                        }
                        Picker("默认时间倍率", selection: $timeScale) {
                            Text("10x").tag(10.0)
                            Text("60x").tag(60.0)
                            Text("120x").tag(120.0)
                        }
                        TextField("随机种子", text: $seedText)
                            .keyboardType(.numberPad)
                    }
                }
            }
            .navigationTitle(NSLocalizedString("worlds.create", comment: ""))
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(isCreating ? "创建中..." : "创建") {
                        create()
                    }
                    .disabled(isCreating || validationError != nil)
                }
            }
            .onAppear {
                selectedTemplateID = initialTemplateID
                if let tpl = selectedTemplate {
                    population = tpl.population.count
                    relationshipMode = tpl.initial_state.relationship_mode
                    psychSexualMode = tpl.motivation.psychsexual_mode
                    timeScale = tpl.runtime.time_scale
                }
                if !service.selectedAgentsForNewWorld.isEmpty {
                    selectedIDs = Set(service.selectedAgentsForNewWorld.map(\.id))
                    generationMode = selectedIDs.count >= population ? "manual" : "hybrid"
                }
            }
            .onChange(of: selectedTemplateID) { newID in
                if let tpl = service.templates.first(where: { $0.id == newID }) {
                    population = tpl.population.count
                    relationshipMode = tpl.initial_state.relationship_mode
                    psychSexualMode = tpl.motivation.psychsexual_mode
                    timeScale = tpl.runtime.time_scale
                }
            }
        }
    }

    private func create() {
        isCreating = true
        errorMessage = nil
        let seed = Int64(seedText) ?? 20261224
        let wid = "\(selectedTemplateID)_\(Int(Date().timeIntervalSince1970) % 100000)"
        let name = worldName.trimmingCharacters(in: .whitespaces).isEmpty
            ? (selectedTemplate?.metadata.name ?? "New World")
            : worldName.trimmingCharacters(in: .whitespaces)
        var payload: [String: Any] = [
            "template_id": selectedTemplateID,
            "world_id": wid,
            "world_name": name,
            "population": population,
            "seed": seed,
            "generation_mode": generationMode,
            "relationship_mode": relationshipMode,
            "personality_mode": personalityMode,
            "psychsexual_mode": psychSexualMode,
            "time_scale": timeScale,
        ]
        if generationMode != "random" && !selectedIDs.isEmpty {
            payload["selected_profile_ids"] = Array(selectedIDs).sorted()
            if let encoded = try? JSONEncoder().encode(selectedProfiles),
               let arr = try? JSONSerialization.jsonObject(with: encoded) {
                payload["partial_agents"] = arr
            }
        }
        Task {
            let ok = await service.createWorld(payload: payload)
            isCreating = false
            if ok {
                service.selectedAgentsForNewWorld.removeAll()
                dismiss()
            } else {
                errorMessage = service.lastError ?? "创建世界失败"
            }
        }
    }
}

private struct AgentMultiPickerView: View {
    let library: [CharacterTemplateItem]
    @Binding var selectedIDs: Set<String>
    let maxCount: Int
    @State private var searchText: String = ""

    private var filtered: [CharacterTemplateItem] {
        let q = searchText.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        if q.isEmpty { return library }
        return library.filter {
            $0.name.lowercased().contains(q) || $0.occupation.lowercased().contains(q)
        }
    }

    var body: some View {
        List(filtered) { prof in
            let isSelected = selectedIDs.contains(prof.id)
            Button {
                if isSelected {
                    selectedIDs.remove(prof.id)
                } else if selectedIDs.count < maxCount {
                    selectedIDs.insert(prof.id)
                }
            } label: {
                HStack {
                    Image(systemName: isSelected ? "checkmark.circle.fill" : "circle")
                        .foregroundStyle(isSelected ? MicrocosmTheme.sageAccent : .secondary)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(prof.name)
                            .foregroundStyle(.primary)
                        Text("\(prof.age)岁 · \(prof.occupation)")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                }
            }
            .disabled(!isSelected && selectedIDs.count >= maxCount)
        }
        .searchable(text: $searchText, prompt: "搜索人物库")
        .navigationTitle("选择居民 (\(selectedIDs.count)/\(maxCount))")
    }
}
