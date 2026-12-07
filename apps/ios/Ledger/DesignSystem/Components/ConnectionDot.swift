import LedgerKit
import SwiftUI

struct ConnectionDot: View {
    let state: ConnectionState
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var pulse = false

    private var color: Color {
        switch state {
        case .connected: return Theme.positive
        case .connecting: return Theme.accent
        case .disconnected: return Theme.textTertiary
        }
    }

    private var label: String {
        switch state {
        case .connected: return "Live"
        case .connecting: return "Connecting"
        case .disconnected: return "Offline"
        }
    }

    var body: some View {
        HStack(spacing: 6) {
            Circle()
                .fill(color)
                .frame(width: 6, height: 6)
                .scaleEffect(pulse && state == .connected ? 1.5 : 1)
                .opacity(pulse && state == .connected ? 0.4 : 1)

            Text(label)
                .font(.caption2.weight(.semibold))
                .foregroundStyle(Theme.textSecondary)
        }
        .padding(.horizontal, 10)
        .padding(.vertical, 6)
        .glassEffect(.regular.tint(Theme.glassTint), in: .capsule)
        .animation(Motion.snappy, value: state)
        .onAppear {
            guard !reduceMotion else { return }
            withAnimation(.easeInOut(duration: 1.1).repeatForever(autoreverses: true)) {
                pulse = true
            }
        }
        .accessibilityElement()
        .accessibilityLabel("Connection status: \(label)")
    }
}
