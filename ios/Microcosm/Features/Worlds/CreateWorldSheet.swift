import SwiftUI

struct CreateWorldSheet: View {
    @ObservedObject var service: EngineService
    @Environment(\.dismiss) private var dismiss

    var initialTemplateID: String = "village"

    @State private var selectedTemplateID: String = "village"
    @State private var worldName: String = ""
    @State private var useAdvanced: Bool = false
    @State private var population: Int = 12
    @State private var relationshipMode: String = "strangers"
    @State private var personalityMode: String = "diverse"
    @State private var psychSexualMode: String = "active"
    @State private var timeScale: Double = 60
    @State private var seedText: String = "20261224"
    @State private var isCreating: Bool = false

    private var selectedTemplate: WorldTemplateItem? {
        service.templates.first { $0.id == selectedTemplateID }
    }

    var body: some View {
        NavigationStack {
            Form {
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

                Section("2. 基础设定") {
                    TextField("世界名称（留空使用模板名称）", text: $worldName)
                    Stepper("居民人数：\(population)", value: $population, in: 2...24)
                    if !service.selectedAgentsForNewWorld.isEmpty {
                        Text("已从人物库预选 \(service.selectedAgentsForNewWorld.count) 名人物，其余按模板规则生成")
                            .font(.caption)
                            .foregroundStyle(MicrocosmTheme.sageAccent)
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
                    .disabled(isCreating)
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
            "relationship_mode": relationshipMode,
            "personality_mode": personalityMode,
            "psychsexual_mode": psychSexualMode,
            "time_scale": timeScale,
        ]
        if !service.selectedAgentsForNewWorld.isEmpty,
           let encoded = try? JSONEncoder().encode(service.selectedAgentsForNewWorld),
           let arr = try? JSONSerialization.jsonObject(with: encoded) {
            payload["partial_agents"] = arr
        }
        Task {
            let ok = await service.createWorld(payload: payload)
            isCreating = false
            if ok {
                service.selectedAgentsForNewWorld.removeAll()
                dismiss()
            }
        }
    }
}
