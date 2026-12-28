import SwiftUI
import UIKit

struct AgentsView: View {
    @ObservedObject var service: EngineService
    @State private var searchText = ""
    @State private var showCreateWithAgents = false
    @State private var agentToEdit: CharacterTemplateItem?
    @State private var agentToDelete: CharacterTemplateItem?
    @State private var showBatchSheet = false
    @State private var showImportSheet = false
    @State private var showSchemaSheet = false
    @State private var importText = ""
    @State private var importFormat = "yaml"
    @State private var exportMsg = ""

    private var filteredAgents: [CharacterTemplateItem] {
        let q = searchText.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        if q.isEmpty { return service.agentLibrary }
        return service.agentLibrary.filter {
            $0.name.lowercased().contains(q) ||
            $0.occupation.lowercased().contains(q) ||
            $0.id.lowercased().contains(q)
        }
    }

    var body: some View {
        NavigationStack {
            List {
                if !service.selectedAgentsForNewWorld.isEmpty {
                    Section("已预选用于新世界 (\(service.selectedAgentsForNewWorld.count))") {
                        Button("使用已选人物创建世界") {
                            showCreateWithAgents = true
                        }
                        .foregroundStyle(MicrocosmTheme.sageAccent)
                        Button("清空预选", role: .destructive) {
                            service.selectedAgentsForNewWorld.removeAll()
                        }
                    }
                }

                Section("可复用人物库 (\(filteredAgents.count))") {
                    ForEach(filteredAgents) { ag in
                        NavigationLink {
                            AgentEditorView(service: service, profile: ag)
                        } label: {
                            HStack {
                                VStack(alignment: .leading, spacing: 3) {
                                    Text("\(ag.name) · \(ag.age)岁 · \(ag.occupation)")
                                        .font(.subheadline)
                                    if let p = ag.personality {
                                        Text(String(format: "开放 %.2f · 外向 %.2f · 共情 %.2f", p.openness, p.extraversion, p.empathy))
                                            .font(.caption)
                                            .foregroundStyle(.secondary)
                                    }
                                }
                                Spacer()
                                let isSelected = service.selectedAgentsForNewWorld.contains(where: { $0.id == ag.id })
                                Button(isSelected ? "已选" : "加入") {
                                    if isSelected {
                                        service.selectedAgentsForNewWorld.removeAll(where: { $0.id == ag.id })
                                    } else {
                                        service.selectedAgentsForNewWorld.append(ag)
                                    }
                                }
                                .buttonStyle(.bordered)
                                .tint(isSelected ? MicrocosmTheme.sageAccent : .secondary)
                            }
                        }
                        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                            Button(role: .destructive) {
                                agentToDelete = ag
                            } label: {
                                Label("删除", systemImage: "trash")
                            }
                            Button {
                                service.cloneAgentProfile(srcID: ag.id, newName: "\(ag.name) 副本")
                            } label: {
                                Label("复制", systemImage: "doc.on.doc")
                            }
                            .tint(MicrocosmTheme.slateMuted)
                            Button {
                                Task {
                                    if let yaml = await service.exportAgent(id: ag.id, format: "yaml") {
                                        UIPasteboard.general.string = yaml
                                        exportMsg = "已导出 \(ag.name) 的 YAML 到剪贴板"
                                    }
                                }
                            } label: {
                                Label("导出", systemImage: "square.and.arrow.up")
                            }
                            .tint(MicrocosmTheme.sageAccent)
                        }
                    }
                }
            }
            .searchable(text: $searchText, prompt: "搜索姓名或职业")
            .navigationTitle(NSLocalizedString("agents.title", comment: ""))
            .toolbar {
                ToolbarItem(placement: .topBarLeading) {
                    Button {
                        showSchemaSheet = true
                    } label: {
                        Image(systemName: "info.circle")
                    }
                }
                ToolbarItem(placement: .topBarTrailing) {
                    Menu {
                        Button {
                            let newID = "agent_\(Int(Date().timeIntervalSince1970) % 100000)"
                            let defaultPersonality = service.agentPresets.first?.personality ?? CharacterPersonalityItem(
                                openness: 0.6, conscientiousness: 0.6, extraversion: 0.55, agreeableness: 0.65,
                                neuroticism: 0.35, empathy: 0.65, jealousy: 0.3, honesty: 0.7,
                                ambition: 0.55, self_esteem: 0.6, curiosity: 0.6, independence: 0.55
                            )
                            agentToEdit = CharacterTemplateItem(
                                id: newID, name: "新居民", gender: "Female", age: 25, occupation: "研究员",
                                personality: defaultPersonality
                            )
                        } label: {
                            Label("手动创建人物", systemImage: "person.badge.plus")
                        }
                        Button {
                            showBatchSheet = true
                        } label: {
                            Label("批量人口生成", systemImage: "person.3")
                        }
                        Button {
                            showImportSheet = true
                        } label: {
                            Label("导入 YAML / JSON", systemImage: "square.and.arrow.down")
                        }
                    } label: {
                        Image(systemName: "plus")
                    }
                }
            }
            .sheet(isPresented: $showCreateWithAgents) {
                CreateWorldSheet(service: service)
            }
            .sheet(item: $agentToEdit) { ag in
                NavigationStack {
                    AgentEditorView(service: service, profile: ag)
                }
            }
            .sheet(isPresented: $showBatchSheet) {
                PopulationGeneratorSheet(service: service)
            }
            .sheet(isPresented: $showSchemaSheet) {
                ParameterSchemaSheet(schema: service.parameterSchema)
            }
            .sheet(isPresented: $showImportSheet) {
                NavigationStack {
                    Form {
                        Picker("格式", selection: $importFormat) {
                            Text("YAML").tag("yaml")
                            Text("JSON").tag("json")
                        }
                        TextEditor(text: $importText)
                            .frame(minHeight: 220)
                            .font(.system(size: 12, design: .monospaced))
                    }
                    .navigationTitle("导入人物 YAML/JSON")
                    .toolbar {
                        ToolbarItem(placement: .cancellationAction) {
                            Button("取消") { showImportSheet = false }
                        }
                        ToolbarItem(placement: .confirmationAction) {
                            Button("导入") {
                                Task {
                                    if await service.importAgents(raw: importText, format: importFormat) {
                                        showImportSheet = false
                                        importText = ""
                                    }
                                }
                            }
                        }
                    }
                }
            }
            .alert("确定从人物库删除此人物吗？不会影响已创建世界中的居民。", isPresented: Binding(
                get: { agentToDelete != nil },
                set: { if !$0 { agentToDelete = nil } }
            )) {
                Button("删除", role: .destructive) {
                    if let ag = agentToDelete {
                        service.deleteAgentProfile(id: ag.id)
                    }
                    agentToDelete = nil
                }
                Button("取消", role: .cancel) { agentToDelete = nil }
            }
            .alert("导出完成", isPresented: Binding(
                get: { !exportMsg.isEmpty },
                set: { if !$0 { exportMsg = "" } }
            )) {
                Button("好", role: .cancel) { exportMsg = "" }
            } message: {
                Text(exportMsg)
            }
        }
    }
}

struct PopulationGeneratorSheet: View {
    @ObservedObject var service: EngineService
    @Environment(\.dismiss) private var dismiss

    @State private var count = 6
    @State private var minAge = 22
    @State private var maxAge = 38
    @State private var presetID = "balanced"
    @State private var diversity = 0.20
    @State private var seedText = "20261224"

    var body: some View {
        NavigationStack {
            Form {
                Stepper("生成人数：\(count)", value: $count, in: 1...24)
                Stepper("最小年龄：\(minAge)", value: $minAge, in: 18...60)
                Stepper("最大年龄：\(maxAge)", value: $maxAge, in: minAge...85)
                Picker("人格预设基线", selection: $presetID) {
                    ForEach(service.agentPresets) { p in
                        Text("\(p.chinese_name) (\(p.name))").tag(p.id)
                    }
                }
                VStack(alignment: .leading) {
                    Text(String(format: "人格多样性离散度：%.2f", diversity))
                        .font(.caption)
                    Slider(value: $diversity, in: 0.05...0.35, step: 0.01)
                }
                TextField("随机种子", text: $seedText)
                    .keyboardType(.numberPad)
            }
            .navigationTitle("批量人口生成")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("生成并入库") {
                        let seed = Int64(seedText) ?? 20261224
                        service.generateAgentBatch(count: count, minAge: minAge, maxAge: maxAge, presetID: presetID, diversity: diversity, seed: seed)
                        dismiss()
                    }
                }
            }
        }
    }
}

struct ParameterSchemaSheet: View {
    let schema: [ParameterMetadataItem]
    @Environment(\.dismiss) private var dismiss
    @State private var query = ""

    private var filtered: [ParameterMetadataItem] {
        let q = query.trimmingCharacters(in: .whitespaces).lowercased()
        if q.isEmpty { return schema }
        return schema.filter {
            $0.english_name.lowercased().contains(q) ||
            $0.chinese_name.lowercased().contains(q) ||
            $0.module.lowercased().contains(q)
        }
    }

    var body: some View {
        NavigationStack {
            List(filtered) { item in
                VStack(alignment: .leading, spacing: 4) {
                    HStack {
                        Text("\(item.chinese_name) · \(item.english_name)")
                            .font(.subheadline)
                        Spacer()
                        Text(item.category)
                            .font(.caption2)
                            .padding(.horizontal, 6)
                            .padding(.vertical, 2)
                            .background(MicrocosmTheme.slateMuted.opacity(0.14))
                            .clipShape(Capsule())
                    }
                    Text(item.psych_meaning)
                        .font(.caption)
                    Text("模块: \(item.module) | 范围: [\(String(format: "%.2f", item.min)), \(String(format: "%.2f", item.max))] | \(item.editable ? "可配置" : "只读派生")")
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                }
                .padding(.vertical, 2)
            }
            .searchable(text: $query, prompt: "搜索参数名或模块")
            .navigationTitle("心理参数字典 (Go Schema)")
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("关闭") { dismiss() }
                }
            }
        }
    }
}
