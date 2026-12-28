import SwiftUI
import UIKit

struct TemplatesView: View {
    @ObservedObject var service: EngineService
    @State private var templateToInstantiate: WorldTemplateItem?
    @State private var templateToEdit: WorldTemplateItem?
    @State private var showImportSheet = false
    @State private var importText = ""
    @State private var importFormat = "yaml"
    @State private var templateToDelete: WorldTemplateItem?
    @State private var templateToRename: WorldTemplateItem?
    @State private var renameText = ""
    @State private var exportedAlertText = ""

    private var builtIns: [WorldTemplateItem] {
        service.templates.filter { $0.metadata.built_in }
    }

    private var customs: [WorldTemplateItem] {
        service.templates.filter { !$0.metadata.built_in }
    }

    var body: some View {
        NavigationStack {
            List {
                Section("内置模板 (Built-in · 只读)") {
                    ForEach(builtIns) { tpl in
                        NavigationLink {
                            TemplateDetailView(service: service, template: tpl)
                        } label: {
                            TemplateRow(tpl: tpl)
                        }
                        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                            Button {
                                templateToInstantiate = tpl
                            } label: {
                                Label("创建世界", systemImage: "plus.circle")
                            }
                            .tint(MicrocosmTheme.sageAccent)
                            Button {
                                service.cloneTemplate(srcID: tpl.id, newName: "\(tpl.metadata.name) 副本")
                            } label: {
                                Label("复制", systemImage: "doc.on.doc")
                            }
                            .tint(MicrocosmTheme.slateMuted)
                        }
                    }
                }

                Section("自定义模板 (Custom)") {
                    if customs.isEmpty {
                        Text("暂无自定义模板，可点击右上角创建空白模板、导入或复制内置模板。")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    } else {
                        ForEach(customs) { tpl in
                            NavigationLink {
                                TemplateDetailView(service: service, template: tpl)
                            } label: {
                                TemplateRow(tpl: tpl)
                            }
                            .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                                Button(role: .destructive) {
                                    templateToDelete = tpl
                                } label: {
                                    Label("删除", systemImage: "trash")
                                }
                                Button {
                                    renameText = tpl.metadata.name
                                    templateToRename = tpl
                                } label: {
                                    Label("重命名", systemImage: "pencil")
                                }
                                .tint(MicrocosmTheme.warmSand)
                                Button {
                                    templateToEdit = tpl
                                } label: {
                                    Label("编辑", systemImage: "slider.horizontal.3")
                                }
                                .tint(MicrocosmTheme.sageAccent)
                            }
                        }
                    }
                }
            }
            .navigationTitle(NSLocalizedString("templates.title", comment: ""))
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Menu {
                        Button {
                            Task {
                                if let created = await service.createBlankTemplate(name: "新自定义模板") {
                                    templateToEdit = created
                                }
                            }
                        } label: {
                            Label("创建空白模板", systemImage: "doc.badge.plus")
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
            .sheet(item: $templateToInstantiate) { tpl in
                CreateWorldSheet(service: service, initialTemplateID: tpl.id)
            }
            .sheet(item: $templateToEdit) { tpl in
                TemplateEditorView(service: service, template: tpl)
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
                    .navigationTitle("导入模板")
                    .toolbar {
                        ToolbarItem(placement: .cancellationAction) {
                            Button("取消") { showImportSheet = false }
                        }
                        ToolbarItem(placement: .confirmationAction) {
                            Button("导入") {
                                Task {
                                    if await service.importTemplate(raw: importText, format: importFormat) {
                                        showImportSheet = false
                                        importText = ""
                                    }
                                }
                            }
                        }
                    }
                }
            }
            .alert("确定删除该自定义模板吗？已有世界不会被删除。", isPresented: Binding(
                get: { templateToDelete != nil },
                set: { if !$0 { templateToDelete = nil } }
            )) {
                Button("删除", role: .destructive) {
                    if let t = templateToDelete {
                        service.deleteCustomTemplate(id: t.id)
                    }
                    templateToDelete = nil
                }
                Button("取消", role: .cancel) { templateToDelete = nil }
            }
            .alert("重命名模板", isPresented: Binding(
                get: { templateToRename != nil },
                set: { if !$0 { templateToRename = nil } }
            )) {
                TextField("模板名称", text: $renameText)
                Button("确认") {
                    if let t = templateToRename, !renameText.trimmingCharacters(in: .whitespaces).isEmpty {
                        service.renameCustomTemplate(id: t.id, newName: renameText)
                    }
                    templateToRename = nil
                }
                Button("取消", role: .cancel) { templateToRename = nil }
            }
            .alert("已复制到剪贴板", isPresented: Binding(
                get: { !exportedAlertText.isEmpty },
                set: { if !$0 { exportedAlertText = "" } }
            )) {
                Button("好", role: .cancel) { exportedAlertText = "" }
            } message: {
                Text(exportedAlertText)
            }
        }
    }
}

private struct TemplateRow: View {
    let tpl: WorldTemplateItem

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack {
                Text(tpl.metadata.name)
                    .font(.headline)
                Spacer()
                Text("v\(tpl.metadata.version)")
                    .font(.caption2)
                    .foregroundStyle(.secondary)
            }
            Text(tpl.metadata.description)
                .font(.caption)
                .foregroundStyle(.secondary)
                .lineLimit(2)
            HStack(spacing: 12) {
                Label("\(tpl.population.count) 人", systemImage: "person.2")
                Label(tpl.runtime.default_days == 0 ? "不限" : "\(tpl.runtime.default_days) 天", systemImage: "calendar")
                Label("Psychsexual: \(tpl.motivation.psychsexual_mode)", systemImage: "brain")
            }
            .font(.caption2)
            .foregroundStyle(.secondary)
        }
        .padding(.vertical, 3)
    }
}

struct TemplateDetailView: View {
    @ObservedObject var service: EngineService
    let template: WorldTemplateItem

    @State private var showInstantiate = false
    @State private var showEditor = false
    @State private var exportMsg = ""

    var body: some View {
        List {
            Section("基础信息") {
                LabeledContent("名称", value: template.metadata.name)
                LabeledContent("版本", value: "v\(template.metadata.version)")
                LabeledContent("类型", value: template.metadata.built_in ? "内置 (只读)" : "自定义")
                Text(template.metadata.description)
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }

            Section("人口与规则") {
                LabeledContent("默认人数", value: "\(template.population.count) 人 (\(template.population.min_age)–\(template.population.max_age) 岁)")
                LabeledContent("默认周期", value: template.runtime.default_days == 0 ? "不限" : "\(template.runtime.default_days) 天")
                LabeledContent("初始关系", value: template.initial_state.relationship_mode)
                LabeledContent("场所数", value: "\(template.environment?.locations.count ?? 0) 个")
            }

            Section("操作") {
                Button("使用此模板创建世界") {
                    showInstantiate = true
                }
                .foregroundStyle(MicrocosmTheme.sageAccent)

                if !template.metadata.built_in {
                    Button("编辑模板") {
                        showEditor = true
                    }
                }

                Button("复制模板") {
                    service.cloneTemplate(srcID: template.id, newName: "\(template.metadata.name) 副本")
                }

                Button("导出 YAML 到剪贴板") {
                    Task {
                        if let raw = await service.exportTemplate(id: template.id, format: "yaml") {
                            UIPasteboard.general.string = raw
                            exportMsg = "已导出 \(template.metadata.name) (YAML, \(raw.count) 字符)"
                        }
                    }
                }
            }
        }
        .navigationTitle(template.metadata.name)
        .sheet(isPresented: $showInstantiate) {
            CreateWorldSheet(service: service, initialTemplateID: template.id)
        }
        .sheet(isPresented: $showEditor) {
            TemplateEditorView(service: service, template: template)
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
