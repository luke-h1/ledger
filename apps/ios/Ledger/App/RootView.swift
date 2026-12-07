import LedgerKit
import SwiftUI

struct RootView: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        ZStack {
            switch model.session.phase {
            case .bootstrapping:
                SplashView()
                    .transition(.opacity)

            case .signedOut:
                AuthView()
                    .transition(.opacity.combined(with: .move(edge: .bottom)))

            case .signedIn(let user):
                RootShellView(user: user)
                    .transition(.opacity)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(AuroraBackground())
        .animation(Motion.smooth, value: model.session.phase)
    }
}

struct SplashView: View {
    @State private var appeared = false

    var body: some View {
        VStack(spacing: 20) {
            LedgerMark(size: 76)
                .scaleEffect(appeared ? 1 : 0.8)
                .opacity(appeared ? 1 : 0)
            Text("Ledger")
                .font(.largeTitle.weight(.bold))
                .foregroundStyle(Theme.textPrimary)
                .opacity(appeared ? 1 : 0)
        }
        .onAppear {
            withAnimation(Motion.bouncy) { appeared = true }
        }
    }
}

struct LedgerMark: View {
    var size: CGFloat = 64

    var body: some View {
        VStack(spacing: size * 0.1) {
            ForEach(0..<3) { index in
                Capsule()
                    .fill(.white.opacity(index == 1 ? 0.95 : 0.7))
                    .frame(width: size * (index == 1 ? 0.5 : 0.34), height: size * 0.08)
            }
        }
        .frame(width: size, height: size)
        .glassEffect(.regular.tint(Theme.accent.opacity(0.8)), in: .rect(cornerRadius: size * 0.28))
    }
}
