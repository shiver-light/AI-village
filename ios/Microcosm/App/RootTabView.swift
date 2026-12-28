import SwiftUI

struct RootTabView: View {
    @ObservedObject var service: EngineService

    var body: some View {
        TabView {
            WorldsView(service: service)
                .tabItem {
                    Label(NSLocalizedString("tab.worlds", comment: ""), systemImage: "globe.asia.australia")
                }

            TemplatesView(service: service)
                .tabItem {
                    Label(NSLocalizedString("tab.templates", comment: ""), systemImage: "square.grid.2x2")
                }

            AgentsView(service: service)
                .tabItem {
                    Label(NSLocalizedString("tab.agents", comment: ""), systemImage: "person.2")
                }

            SettingsView(service: service)
                .tabItem {
                    Label(NSLocalizedString("tab.settings", comment: ""), systemImage: "gearshape")
                }
        }
        .tint(MicrocosmTheme.sageAccent)
    }
}
