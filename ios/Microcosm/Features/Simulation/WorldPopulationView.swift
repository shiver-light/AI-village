import SwiftUI

struct WorldPopulationView: View {
    @ObservedObject var service: EngineService

    @State private var showLibraryPicker = false
    @State private var showNewResidentSheet = false
    @State private var agentPendingRemoval: AgentSummary?
    @State private var actionError: String?
    @State private var isWorking = false

    var body: some View {
        List {
            if let actionError {
                Section {
                    Label(actionError, systemImage: "exclamationmark.triangle.fill")
                        .foregroundStyle(.red)
                        .font(.caption)
                }
            }

            Section("引入新居民") {
                Button {
                    actionError = nil
                    showLibraryPicker = true
                } label: {
                    Label("从人物库引入居民", systemImage: "person.badge.plus")
                }
                .disabled(isWorking || service.agentLibrary.isEmpty)

                Button {
                    actionError = nil
                    showNewResidentSheet = true
                } label: {
                    Label("在当前世界创建新居民", systemImage: "square.and.pencil")
                }
                .disabled(isWorking)

                Button {
                    actionError = nil
                    isWorking = true
                    Task {
                        let ok = await service.generateAndAddAgentToActiveWorld(saveToLibrary: false)
                        isWorking = false
                        if !ok {
                            actionError = service.lastError ?? "随机生成居民失败"
                        }
                    }
                } label: {
                    Label("随机生成新居民加入", systemImage: "dice")
                }
                .disabled(isWorking)
            }

            Section("当前居民 (\(service.activeAgents.count))") {
                ForEach(service.activeAgents) { ag in
                    HStack {
                        VStack(alignment: .leading, spacing: 3) {
                            Text("\(ag.name) · \(ag.age)岁 · \(ag.occupation)")
                                .font(.subheadline)
                            HStack(spacing: 8) {
                                if let home = ag.home_id, !home.isEmpty {
                                    Text("居所: \(home)")
                                }
                                if let src = ag.source_profile_id, !src.isEmpty {
                                    Text("来源档案: \(src) v\(ag.profile_version ?? 1)")
                                        .foregroundStyle(MicrocosmTheme.sageAccent)
                                } else {
                                    Text("世界原生生成")
                                }
                            }
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                        }
                        Spacer()
                    }
                    .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                        Button(role: .destructive) {
                            agentPendingRemoval = ag
                        } label: {
                            Label("移出", systemImage: "person.badge.minus")
                        }
                    }
                }
            }
        }
        .navigationTitle("居民管理")
        .sheet(isPresented: $showLibraryPicker) {
            LibraryAgentSelectSheet(service: service) { profile in
                isWorking = true
                actionError = nil
                Task {
                    let ok = await service.addAgentToActiveWorld(profileID: profile.id)
                    isWorking = false
                    if !ok {
                        actionError = service.lastError ?? "无法加入居民"
                    }
                }
            }
        }
        .sheet(isPresented: $showNewResidentSheet) {
            QuickCreateWorldResidentSheet(service: service) { errMsg in
                actionError = errMsg
            }
        }
        .alert("移出居民？", isPresented: Binding(
            get: { agentPendingRemoval != nil },
            set: { if !$0 { agentPendingRemoval = nil } }
        )) {
            Button("移出", role: .destructive) {
                guard let ag = agentPendingRemoval else { return }
                agentPendingRemoval = nil
                isWorking = true
                actionError = nil
                Task {
                    let ok = await service.removeAgentFromActiveWorld(agentID: ag.id)
                    isWorking = false
                    if !ok {
                        actionError = service.lastError ?? "移出居民失败"
                    }
                }
            }
            Button("取消", role: .cancel) { agentPendingRemoval = nil }
        } message: {
            if let ag = agentPendingRemoval {
                Text("将「\(ag.name)」从当前世界移出？历史事件会保留，且不会删除人物库中的原始档案。")
            }
        }
    }
}

private struct LibraryAgentSelectSheet: View {
    @ObservedObject var service: EngineService
    @Environment(\.dismiss) private var dismiss
    let onSelect: (CharacterTemplateItem) -> Void
    @State private var searchText = ""

    private var filtered: [CharacterTemplateItem] {
        let q = searchText.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        if q.isEmpty { return service.agentLibrary }
        return service.agentLibrary.filter {
            $0.name.lowercased().contains(q) || $0.occupation.lowercased().contains(q)
        }
    }

    var body: some View {
        NavigationStack {
            List(filtered) { prof in
                Button {
                    onSelect(prof)
                    dismiss()
                } label: {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(prof.name)
                            .foregroundStyle(.primary)
                        Text("\(prof.age)岁 · \(prof.occupation)")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                }
            }
            .searchable(text: $searchText, prompt: "搜索人物库")
            .navigationTitle("从人物库引入")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("关闭") { dismiss() }
                }
            }
        }
    }
}

private struct QuickCreateWorldResidentSheet: View {
    @ObservedObject var service: EngineService
    @Environment(\.dismiss) private var dismiss
    let onError: (String?) -> Void

    @State private var name = ""
    @State private var age = 26
    @State private var gender = "Female"
    @State private var occupation = "自由职业者"
    @State private var saveToLibrary = true
    @State private var isSubmitting = false
    @State private var localError: String?

    var body: some View {
        NavigationStack {
            Form {
                if let localError {
                    Section {
                        Label(localError, systemImage: "exclamationmark.triangle.fill")
                            .foregroundStyle(.red)
                            .font(.caption)
                    }
                }
                Section("新居民信息") {
                    TextField("姓名", text: $name)
                    Stepper("年龄：\(age)（>=18）", value: $age, in: 18...100)
                    Picker("性别", selection: $gender) {
                        Text("女 (Female)").tag("Female")
                        Text("男 (Male)").tag("Male")
                    }
                    TextField("职业", text: $occupation)
                    Toggle("同时保存到人物库", isOn: $saveToLibrary)
                }
            }
            .navigationTitle("创建新居民")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(isSubmitting ? "加入中..." : "加入世界") {
                        submit()
                    }
                    .disabled(isSubmitting || name.trimmingCharacters(in: .whitespaces).isEmpty)
                }
            }
        }
    }

    private func submit() {
        isSubmitting = true
        localError = nil
        let trimmed = name.trimmingCharacters(in: .whitespaces)
        let newID = "resident_\(Int(Date().timeIntervalSince1970) % 100000)"
        let profile = CharacterTemplateItem(
            id: newID,
            name: trimmed,
            gender: gender,
            age: age,
            occupation: occupation.trimmingCharacters(in: .whitespaces).isEmpty ? "居民" : occupation,
            avatar_id: newID,
            preset_id: "balanced",
            evolution_enabled: false,
            likes: ["散步"],
            dislikes: ["喧闹"],
            personality: CharacterPersonalityItem(
                openness: 0.6, conscientiousness: 0.6, extraversion: 0.55, agreeableness: 0.65,
                neuroticism: 0.35, empathy: 0.65, jealousy: 0.3, honesty: 0.7,
                ambition: 0.55, self_esteem: 0.6, curiosity: 0.6, independence: 0.55
            )
        )
        Task {
            if saveToLibrary {
                _ = await service.saveAgentProfile(profile)
            }
            let ok = await service.addInlineAgentToActiveWorld(profile)
            isSubmitting = false
            if ok {
                onError(nil)
                dismiss()
            } else {
                let err = service.lastError ?? "加入世界失败"
                localError = err
                onError(err)
            }
        }
    }
}
