import LedgerKit
import SwiftUI

struct RangeSelector: View {
    @Binding var range: PriceRange
    @Namespace private var glass

    var body: some View {
        GlassEffectContainer(spacing: 4) {
            HStack(spacing: 4) {
                ForEach(PriceRange.allCases) { option in
                    let isSelected = range == option
                    Button {
                        withAnimation(Motion.snappy) { range = option }
                    } label: {
                        Text(option.rawValue)
                            .font(.footnote.weight(.semibold))
                            .foregroundStyle(isSelected ? Theme.textPrimary : Theme.textSecondary)
                            .frame(maxWidth: .infinity)
                            .frame(height: 34)
                    }
                    .buttonStyle(.pressable)
                    .glassEffect(
                        isSelected ? .regular.tint(Theme.surfaceRaised).interactive() : .identity,
                        in: .capsule
                    )
                    .glassEffectID(isSelected ? "selected" : option.rawValue, in: glass)
                    .accessibilityLabel(option.rawValue)
                    .accessibilityAddTraits(isSelected ? [.isSelected] : [])
                }
            }
        }
        .padding(4)
        .glassEffect(.regular.tint(Theme.glassTint), in: .capsule)
        .sensoryFeedback(.selection, trigger: range)
    }
}
