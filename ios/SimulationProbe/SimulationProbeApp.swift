import SwiftUI
import BackgroundTasks

@main
struct SimulationProbeApp: App {
    @StateObject private var vm = SimulationViewModel()
    @Environment(\.scenePhase) private var scenePhase

    init() {
        BGTaskScheduler.shared.register(
            forTaskWithIdentifier: "com.betweenmountains.simulationprobe.refresh",
            using: nil
        ) { task in
            task.setTaskCompleted(success: true)
        }
        BGTaskScheduler.shared.register(
            forTaskWithIdentifier: "com.betweenmountains.simulationprobe.processing",
            using: nil
        ) { task in
            task.setTaskCompleted(success: true)
        }
    }

    var body: some Scene {
        WindowGroup {
            ContentView(vm: vm)
                .onChange(of: scenePhase) { newPhase in
                    switch newPhase {
                    case .background:
                        vm.handleDidEnterBackground()
                    case .active:
                        vm.performOfflineCatchupIfNeeded()
                    default:
                        break
                    }
                }
        }
    }
}
