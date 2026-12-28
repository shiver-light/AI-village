import SwiftUI

struct SimulationDetailView: View {
    @ObservedObject var service: EngineService
    let worldID: String

    var body: some View {
        List {
            if let ws = service.worldState {
                Section("世界状态") {
                    LabeledContent("时间", value: "第 \(ws.day) 天 · \(ws.date) \(ws.time)")
                    LabeledContent("天气与阶段", value: "\(ws.weather) · \(ws.phase)")
                    LabeledContent("状态", value: ws.paused ? "已暂停" : (service.isComputing ? "仿真推进中" : "就绪"))
                    LabeledContent("居民 / 事件", value: "\(ws.population) 人 · \(ws.event_seq) 条事件")
                    NavigationLink {
                        WorldObservationView(service: service)
                    } label: {
                        Label("进入世界观察 (地图 / 场所 / 纪事)", systemImage: "map")
                            .foregroundStyle(MicrocosmTheme.sageAccent)
                    }
                    NavigationLink {
                        SocialNetworkView(service: service)
                    } label: {
                        Label("社会关系网络图谱 (Social Network)", systemImage: "point.3.connected.trianglepath.dotted")
                            .foregroundStyle(MicrocosmTheme.slateMuted)
                    }
                }

                Section("仿真控制") {
                    if let job = service.activeJob, service.isComputing {
                        VStack(alignment: .leading, spacing: 6) {
                            ProgressView(value: job.progress_fraction)
                            Text("已完成 \(job.completed_sim_seconds)s / \(job.target_sim_seconds)s")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                    }

                    HStack(spacing: 10) {
                        Button(ws.paused ? NSLocalizedString("sim.resume", comment: "") : NSLocalizedString("sim.pause", comment: "")) {
                            service.togglePause()
                        }
                        .buttonStyle(.bordered)

                        if service.isComputing {
                            Button(NSLocalizedString("sim.cancel", comment: ""), role: .destructive) {
                                service.cancelActiveTask()
                            }
                            .buttonStyle(.bordered)
                        } else {
                            Button(NSLocalizedString("sim.checkpoint", comment: "")) {
                                service.saveCheckpoint()
                            }
                            .buttonStyle(.bordered)
                        }
                    }

                    HStack(spacing: 8) {
                        Button("+1 小时") { service.advanceActiveWorld(seconds: 3600) }
                            .buttonStyle(.borderedProminent)
                            .tint(MicrocosmTheme.sageAccent)
                            .disabled(service.isComputing || ws.paused)
                        Button("+1 天") { service.advanceActiveWorld(seconds: 86400) }
                            .buttonStyle(.bordered)
                            .disabled(service.isComputing || ws.paused)
                        Button("+7 天") { service.advanceActiveWorld(seconds: 7 * 86400) }
                            .buttonStyle(.bordered)
                            .disabled(service.isComputing || ws.paused)
                    }

                    Picker("时间倍率", selection: Binding(
                        get: { ws.time_scale },
                        set: { service.setTimeScale($0) }
                    )) {
                        Text("1x").tag(1.0)
                        Text("10x").tag(10.0)
                        Text("60x").tag(60.0)
                        Text("120x").tag(120.0)
                    }

                    Button(NSLocalizedString("sim.catchup", comment: "")) {
                        service.runOfflineCatchUp()
                    }
                    .disabled(service.isComputing || ws.paused)
                }

                Section("人物行动摘要 (\(service.activeAgents.count))") {
                    NavigationLink {
                        WorldPopulationView(service: service)
                    } label: {
                        Label("居民管理（引入 / 新建 / 移出）", systemImage: "person.2.badge.gearshape")
                            .foregroundStyle(MicrocosmTheme.sageAccent)
                    }
                    ForEach(service.activeAgents) { ag in
                        NavigationLink {
                            AgentInspectorView(service: service, agentID: ag.id)
                        } label: {
                            HStack {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text("\(ag.name) · \(ag.occupation)")
                                        .font(.subheadline)
                                    Text(ag.current_action?.type ?? "空闲")
                                        .font(.caption)
                                        .foregroundStyle(.secondary)
                                }
                                Spacer()
                                if let emo = ag.emotions?.happiness {
                                    Text(String(format: "愉悦 %.0f%%", emo * 100))
                                        .font(.caption2)
                                        .foregroundStyle(.secondary)
                                }
                            }
                        }
                    }
                }

                Section("最新世界事件") {
                    if service.activeEvents.isEmpty {
                        Text("暂无事件")
                            .foregroundStyle(.secondary)
                    } else {
                        ForEach(service.activeEvents.reversed().prefix(15)) { ev in
                            VStack(alignment: .leading, spacing: 2) {
                                Text(ev.summary)
                                    .font(.subheadline)
                                Text("#\(ev.sequence) · \(ev.event_type)")
                                    .font(.caption2)
                                    .foregroundStyle(.secondary)
                            }
                        }
                    }
                }
            } else {
                ProgressView("正在加载世界...")
            }

            if !service.lastError.isEmpty {
                Section("状态提示") {
                    Text(service.lastError)
                        .font(.caption)
                        .foregroundStyle(.red)
                }
            }
        }
        .navigationTitle(service.worldState?.world_name ?? worldID)
        .task {
            await service.openWorld(worldID: worldID)
        }
    }
}
