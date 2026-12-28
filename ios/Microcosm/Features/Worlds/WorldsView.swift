import SwiftUI

struct WorldsView: View {
    @ObservedObject var service: EngineService
    @State private var showCreateSheet = false
    @State private var worldToDelete: WorldSummary?
    @State private var worldToRename: WorldSummary?
    @State private var renameText = ""
    @State private var showArchived = false

    private var visibleWorlds: [WorldSummary] {
        service.worlds.filter { w in
            let isArch = service.archivedWorldIDs.contains(w.world_id)
            return showArchived ? isArch : !isArch
        }
    }

    var body: some View {
        NavigationStack {
            List {
                if visibleWorlds.isEmpty {
                    VStack(alignment: .leading, spacing: 8) {
                        Text(NSLocalizedString("worlds.empty", comment: ""))
                            .foregroundStyle(.secondary)
                        Text(NSLocalizedString("app.tagline", comment: ""))
                            .font(.caption)
                            .foregroundStyle(MicrocosmTheme.sageAccent)
                    }
                    .padding(.vertical, 12)
                } else {
                    ForEach(visibleWorlds) { world in
                        NavigationLink(value: world.world_id) {
                            WorldRow(world: world, isActive: service.activeWorldID == world.world_id)
                        }
                        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                            Button(role: .destructive) {
                                worldToDelete = world
                            } label: {
                                Label(NSLocalizedString("worlds.delete", comment: ""), systemImage: "trash")
                            }
                            Button {
                                service.toggleArchive(worldID: world.world_id)
                            } label: {
                                Label(service.archivedWorldIDs.contains(world.world_id) ? "恢复" : "归档", systemImage: "archivebox")
                            }
                            .tint(MicrocosmTheme.warmSand)
                            Button {
                                service.cloneWorld(srcID: world.world_id, newName: "\(world.world_name) 副本")
                            } label: {
                                Label(NSLocalizedString("worlds.clone", comment: ""), systemImage: "doc.on.doc")
                            }
                            .tint(MicrocosmTheme.slateMuted)
                            Button {
                                renameText = world.world_name
                                worldToRename = world
                            } label: {
                                Label(NSLocalizedString("worlds.rename", comment: ""), systemImage: "pencil")
                            }
                            .tint(MicrocosmTheme.sageAccent)
                        }
                    }
                }
            }
            .navigationTitle(NSLocalizedString("worlds.title", comment: ""))
            .navigationDestination(for: String.self) { worldID in
                SimulationDetailView(service: service, worldID: worldID)
            }
            .toolbar {
                ToolbarItem(placement: .topBarLeading) {
                    Button(showArchived ? "活跃世界" : "已归档") {
                        showArchived.toggle()
                    }
                    .font(.subheadline)
                }
                ToolbarItem(placement: .topBarTrailing) {
                    Button {
                        showCreateSheet = true
                    } label: {
                        Image(systemName: "plus")
                    }
                }
            }
            .sheet(isPresented: $showCreateSheet) {
                CreateWorldSheet(service: service)
            }
            .alert(NSLocalizedString("worlds.delete_confirm", comment: ""), isPresented: Binding(
                get: { worldToDelete != nil },
                set: { if !$0 { worldToDelete = nil } }
            )) {
                Button(NSLocalizedString("worlds.delete", comment: ""), role: .destructive) {
                    if let w = worldToDelete {
                        service.deleteWorld(worldID: w.world_id)
                    }
                    worldToDelete = nil
                }
                Button("取消", role: .cancel) { worldToDelete = nil }
            }
            .alert(NSLocalizedString("worlds.rename", comment: ""), isPresented: Binding(
                get: { worldToRename != nil },
                set: { if !$0 { worldToRename = nil } }
            )) {
                TextField("世界名称", text: $renameText)
                Button("确认") {
                    if let w = worldToRename, !renameText.trimmingCharacters(in: .whitespaces).isEmpty {
                        service.renameWorld(worldID: w.world_id, newName: renameText)
                    }
                    worldToRename = nil
                }
                Button("取消", role: .cancel) { worldToRename = nil }
            }
            .refreshable {
                await service.refreshAll()
            }
        }
    }
}

private struct WorldRow: View {
    let world: WorldSummary
    let isActive: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 5) {
            HStack {
                Text(world.world_name)
                    .font(.headline)
                Spacer()
                Text(isActive ? (world.state ?? "Ready") : "已存档")
                    .font(.caption2)
                    .padding(.horizontal, 8)
                    .padding(.vertical, 3)
                    .background(MicrocosmTheme.sageAccent.opacity(isActive ? 0.18 : 0.08))
                    .foregroundStyle(MicrocosmTheme.sageAccent)
                    .clipShape(Capsule())
            }
            HStack(spacing: 12) {
                Label("\(world.population) 人", systemImage: "person.2")
                if let day = world.day, day > 0 {
                    Label("第 \(day) 天 \(world.time ?? "")", systemImage: "clock")
                } else {
                    Label("Seed \(world.seed)", systemImage: "sparkles")
                }
            }
            .font(.caption)
            .foregroundStyle(.secondary)
            if let ev = world.last_event, !ev.isEmpty {
                Text(ev)
                    .font(.caption2)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
            }
        }
        .padding(.vertical, 4)
    }
}
