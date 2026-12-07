import LedgerKit
import SwiftUI

struct SendSuccessView: View {
    let amount: Money
    let symbol: String
    let onDone: () -> Void

    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var appeared = false
    @State private var ring = false

    var body: some View {
        VStack(spacing: 24) {
            Spacer()
            ZStack {
                Circle()
                    .stroke(Theme.positive.opacity(0.5), lineWidth: 2)
                    .frame(width: 120, height: 120)
                    .scaleEffect(ring ? 1.6 : 0.8)
                    .opacity(ring ? 0 : 1)

                Image(systemName: "checkmark")
                    .font(.system(size: 50, weight: .bold))
                    .foregroundStyle(Theme.positive)
                    .frame(width: 120, height: 120)
                    .glassEffect(.regular.tint(Theme.positive.opacity(0.18)), in: .circle)
                    .scaleEffect(appeared ? 1 : 0.2)
            }
            .scaleEffect(appeared ? 1 : 0.6)

            VStack(spacing: 8) {
                Text("Sent")
                    .font(.largeTitle.weight(.bold))
                    .foregroundStyle(Theme.textPrimary)
                Text("\(Formatting.amount(amount, maxFractionDigits: 8)) \(symbol) is on its way.")
                    .font(.subheadline)
                    .foregroundStyle(Theme.textSecondary)
                    .multilineTextAlignment(.center)
            }
            .opacity(appeared ? 1 : 0)
            .offset(y: appeared ? 0 : 12)

            Spacer()
            PrimaryButton(title: "Done", action: onDone)
                .padding(.horizontal, 20)
        }
        .padding(.bottom, 20)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(AuroraBackground())
        .navigationBarBackButtonHidden()
        .sensoryFeedback(.success, trigger: appeared)
        .onAppear {
            guard !reduceMotion else {
                appeared = true
                return
            }
            withAnimation(Motion.celebrate) { appeared = true }
            withAnimation(.easeOut(duration: 1.1).delay(0.1)) { ring = true }
        }
    }
}
