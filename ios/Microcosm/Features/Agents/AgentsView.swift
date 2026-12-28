import SwiftUI

struct AgentsView: View {
    @ObservedObject var service: EngineService
    @State private var showCreateWithAgents = false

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

                Section("可复用人物库 (\(service.agentLibrary.count))") {
                    ForEach(service.agentLibrary) { ag in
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
                }
            }
            .navigationTitle(NSLocalizedString("agents.title", comment: ""))
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("随机生成 6 人") {
                        service.generateRandomAgents(templateID: "island", count: 6, seed: Int64(Date().timeIntervalSince1970))
                    }
                }
            }
            .sheet(isPresented: $showCreateWithAgents) {
                CreateWorldSheet(service: service)
            }
        }
    }
}
