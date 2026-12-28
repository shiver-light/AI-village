import SwiftUI
import BackgroundTasks

@main
struct MicrocosmApp: App {
    @StateObject private var service = EngineService()
    @Environment(\.scenePhase) private var scenePhase

    init() {
        BGTaskScheduler.shared.register(
            forTaskWithIdentifier: "com.betweenmountains.microcosm.refresh",
            using: nil
        ) { task in
            task.setTaskCompleted(success: true)
        }
        BGTaskScheduler.shared.register(
            forTaskWithIdentifier: "com.betweenmountains.microcosm.processing",
            using: nil
        ) { task in
            task.setTaskCompleted(success: true)
        }
    }

    var body: some Scene {
        WindowGroup {
            RootTabView(service: service)
                .onAppear {
                    service.bootstrap()
                }
                .onChange(of: scenePhase) { newPhase in
                    switch newPhase {
                    case .background:
                        service.handleDidEnterBackground()
                    case .active:
                        service.handleDidBecomeActive()
                    default:
                        break
                    }
                }
        }
    }
}
