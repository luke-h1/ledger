import SwiftUI

struct AuroraBackground: View {
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var drift = false

    var body: some View {
        Theme.background
            .overlay(alignment: .topLeading) {
                bloom(Theme.accent.opacity(0.22), size: 460)
                    .offset(x: drift ? -200 : -160, y: drift ? -220 : -180)
            }
            .overlay(alignment: .bottomTrailing) {
                bloom(Theme.positive.opacity(0.08), size: 380)
                    .offset(x: drift ? 160 : 120, y: drift ? 120 : 160)
            }
            .clipped()
            .ignoresSafeArea()
            .onAppear {
                guard !reduceMotion else { return }
                withAnimation(.easeInOut(duration: 18).repeatForever(autoreverses: true)) {
                    drift = true
                }
            }
    }

    private func bloom(_ color: Color, size: CGFloat) -> some View {
        Circle()
            .fill(color)
            .frame(width: size, height: size)
            .blur(radius: 120)
    }
}
