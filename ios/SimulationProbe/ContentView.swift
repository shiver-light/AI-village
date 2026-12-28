import SwiftUI

struct ContentView: View {
    @ObservedObject var vm: SimulationViewModel

    var body: some View {
        NavigationView {
            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    GroupBox("世界状态 (Engine \(vm.engineVersion))") {
                        VStack(alignment: .leading, spacing: 6) {
                            Text("世界时间: \(vm.worldTimeText)")
                            Text("居民数量: \(vm.population) | 事件数: \(vm.eventCount)")
                            Text("快照状态: \(vm.snapshotStatus)")
                                .font(.caption)
                                .foregroundColor(.secondary)
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                    }

                    GroupBox("性能与内存") {
                        VStack(alignment: .leading, spacing: 6) {
                            ProgressView(value: vm.progress)
                            Text(String(format: "耗时: %.1f ms | 倍率: %.1fx", vm.elapsedMs, vm.realtimeFactor))
                            Text(vm.memoryText)
                                .font(.caption)
                                .foregroundColor(.secondary)
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                    }

                    if !vm.lastError.isEmpty {
                        Text("错误: \(vm.lastError)")
                            .font(.caption)
                            .foregroundColor(.red)
                            .padding(8)
                            .background(Color.red.opacity(0.1))
                            .cornerRadius(6)
                    }

                    LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 10) {
                        Button("1. 初始化世界") { vm.initializeWorld() }
                            .buttonStyle(.borderedProminent)
                        Button("2. 模拟 1 小时") { vm.simulate(seconds: 3600, label: "模拟 1 小时") }
                            .buttonStyle(.bordered)
                            .disabled(!vm.isWorldOpen || vm.isRunning)
                        Button("3. 模拟 1 天") { vm.simulate(seconds: 86400, label: "模拟 1 天") }
                            .buttonStyle(.bordered)
                            .disabled(!vm.isWorldOpen || vm.isRunning)
                        Button("4. 模拟 7 天") { vm.simulate(seconds: 7 * 86400, label: "模拟 7 天") }
                            .buttonStyle(.bordered)
                            .disabled(!vm.isWorldOpen || vm.isRunning)
                        Button("5. 保存快照") { vm.saveCheckpoint() }
                            .buttonStyle(.bordered)
                            .disabled(!vm.isWorldOpen || vm.isRunning)
                        Button("6. 关闭引擎") { vm.closeEngine() }
                            .buttonStyle(.bordered)
                            .disabled(!vm.isWorldOpen || vm.isRunning)
                        Button("7. 恢复世界") { vm.restoreWorld() }
                            .buttonStyle(.bordered)
                            .disabled(vm.isRunning)
                        Button("8. 清理实验数据") { vm.cleanupData() }
                            .buttonStyle(.bordered)
                            .tint(.red)
                            .disabled(vm.isRunning)
                    }

                    HStack {
                        if vm.isRunning {
                            Button("取消模拟") { vm.cancelSimulation() }
                                .buttonStyle(.borderedProminent)
                                .tint(.orange)
                        }
                        Button("模拟离线补算 (10m)") { vm.performOfflineCatchupIfNeeded(simulatedOfflineSeconds: 600) }
                            .buttonStyle(.bordered)
                            .disabled(!vm.isWorldOpen || vm.isRunning)
                        Button("复制日志") { vm.copyLogsToPasteboard() }
                            .buttonStyle(.bordered)
                    }

                    GroupBox("运行日志") {
                        VStack(alignment: .leading, spacing: 4) {
                            ForEach(vm.logLines.suffix(15), id: \.self) { line in
                                Text(line)
                                    .font(.system(size: 11, design: .monospaced))
                                    .frame(maxWidth: .infinity, alignment: .leading)
                            }
                        }
                    }
                }
                .padding()
            }
            .navigationTitle("SimulationProbe M0")
        }
    }
}
