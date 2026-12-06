import SwiftUI

struct AuroraBackground: View {
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var drift = false

    var body: some View {
        ZStack {
            Theme.background.ignoresSafeArea()

            bloom(Theme.accent.opacity(0.5), size: 420)
                .offset(x: drift ? -120 : -160, y: drift ? -260 : -300)

            bloom(Theme.accentBlue.opacity(0.38), size: 360)
                .offset(x: drift ? 150 : 180, y: drift ? -40 : 10)

            bloom(Theme.accentBright.opacity(0.22), size: 300)
                .offset(x: drift ? -80 : -40, y: drift ? 260 : 300)
        }
        .ignoresSafeArea()
        .onAppear {
            guard !reduceMotion else { return }
            withAnimation(.easeInOut(duration: 14).repeatForever(autoreverses: true)) {
                drift = true
            }
        }
    }

    private func bloom(_ color: Color, size: CGFloat) -> some View {
        Circle()
            .fill(color)
            .frame(width: size, height: size)
            .blur(radius: 110)
            .blendMode(.plusLighter)
    }
}
