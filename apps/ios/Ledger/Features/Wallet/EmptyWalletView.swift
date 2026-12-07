import SwiftUI

struct EmptyWalletView: View {
    let isFunding: Bool
    let fund: () async -> Void

    var body: some View {
        GlassCard(padding: 24) {
            VStack(spacing: 14) {
                Image(systemName: "sparkles")
                    .font(.system(size: 30, weight: .semibold))
                    .foregroundStyle(Theme.accent)
                Text("Fund your wallet")
                    .font(.title3.weight(.semibold))
                    .foregroundStyle(Theme.textPrimary)
                Text("Drop testnet funds in and watch your balance update live.")
                    .font(.subheadline)
                    .foregroundStyle(Theme.textSecondary)
                    .multilineTextAlignment(.center)
                PrimaryButton(title: "Use faucet", systemImage: "drop.fill", isLoading: isFunding) {
                    Task { await fund() }
                }
                .padding(.top, 4)
            }
            .frame(maxWidth: .infinity)
        }
    }
}
