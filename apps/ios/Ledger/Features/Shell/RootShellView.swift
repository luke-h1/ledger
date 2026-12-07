import LedgerKit
import SwiftUI

struct RootShellView: View {
    let user: User
    @Environment(AppModel.self) private var model
    @State private var tab: ShellTab = .wallet

    var body: some View {
        TabView(selection: $tab) {
            ForEach(ShellTab.allCases) { item in
                Tab(item.title, systemImage: item.icon, value: item) {
                    switch item {
                    case .wallet: WalletView()
                    case .activity: ActivityView()
                    case .settings: SettingsView(user: user)
                    }
                }
            }
        }
        .tint(Theme.accent)
        .tabBarMinimizeBehavior(.onScrollDown)
        .task { await model.loadSignedInData() }
        .onAppear(perform: applyLaunchTabOverride)
    }

    private func applyLaunchTabOverride() {
        #if DEBUG
            let args = ProcessInfo.processInfo.arguments
            if let index = args.firstIndex(of: "--tab"), index + 1 < args.count,
                let requested = ShellTab(rawValue: args[index + 1])
            {
                tab = requested
            }
        #endif
    }
}
