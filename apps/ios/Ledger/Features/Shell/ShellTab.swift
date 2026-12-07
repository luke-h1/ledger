import Foundation

enum ShellTab: String, CaseIterable, Identifiable {
    case wallet, activity, settings

    var id: String { rawValue }

    var title: String {
        switch self {
        case .wallet: return "Wallet"
        case .activity: return "Activity"
        case .settings: return "Settings"
        }
    }

    var icon: String {
        switch self {
        case .wallet: return "wallet.bifold.fill"
        case .activity: return "clock.arrow.circlepath"
        case .settings: return "gearshape.fill"
        }
    }
}
