import SwiftUI

struct TemplatesView: View {
    @ObservedObject var service: EngineService
    @State private var templateToInstantiate: WorldTemplateItem?

    var body: some View {
        NavigationStack {
            List {
                ForEach(service.templates) { tpl in
                    VStack(alignment: .leading, spacing: 6) {
                        HStack {
                            Text(tpl.metadata.name)
                                .font(.headline)
                            Spacer()
                            Text(tpl.metadata.built_in ? "内置" : "自定义")
                                .font(.caption2)
                                .padding(.horizontal, 8)
                                .padding(.vertical, 2)
                                .background(MicrocosmTheme.slateMuted.opacity(0.14))
                                .clipShape(Capsule())
                        }
                        Text(tpl.metadata.description)
                            .font(.caption)
                            .foregroundStyle(.secondary)
                        HStack(spacing: 12) {
                            Label("默认 \(tpl.population.count) 人", systemImage: "person.2")
                            Label(tpl.runtime.default_days == 0 ? "不限周期" : "\(tpl.runtime.default_days) 天", systemImage: "calendar")
                            Label("关系: \(tpl.initial_state.relationship_mode)", systemImage: "link")
                        }
                        .font(.caption2)
                        .foregroundStyle(.secondary)

                        HStack(spacing: 10) {
                            Button("以此创建世界") {
                                templateToInstantiate = tpl
                            }
                            .buttonStyle(.bordered)
                            .tint(MicrocosmTheme.sageAccent)

                            Button("复制模板") {
                                service.cloneTemplate(srcID: tpl.id, newName: "\(tpl.metadata.name) 副本")
                            }
                            .buttonStyle(.bordered)
                        }
                        .padding(.top, 4)
                    }
                    .padding(.vertical, 4)
                }
            }
            .navigationTitle(NSLocalizedString("templates.title", comment: ""))
            .sheet(item: $templateToInstantiate) { tpl in
                CreateWorldSheet(service: service, initialTemplateID: tpl.id)
            }
        }
    }
}
