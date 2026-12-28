import SwiftUI
import SimulationCore

struct SettingsView: View {
    @ObservedObject var service: EngineService

    var body: some View {
        NavigationStack {
            Form {
                Section("后台与补算策略") {
                    Picker("返回前台时", selection: Binding(
                        get: { service.backgroundStrategy },
                        set: { service.setBackgroundStrategy($0) }
                    )) {
                        Text("仅手动触发补算").tag("manual")
                        Text("自动执行离线补算").tag("auto_catchup")
                    }
                    Text("App 进入后台时会在系统允许的短暂窗口内自动保存检查点；遵循 iOS 官方后台运行规范，不进行永久后台保活。")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }

                Section("Microcosm Engine") {
                    LabeledContent("Core Engine", value: "Microcosm Engine \(MobileEngineVersion())")
                    LabeledContent("Simulation Runtime", value: "Microcosm Runtime (Unified)")
                    LabeledContent("Philosophy", value: NSLocalizedString("app.tagline", comment: ""))
                }
            }
            .navigationTitle(NSLocalizedString("settings.title", comment: ""))
        }
    }
}
