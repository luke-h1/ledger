import LedgerKit
import SwiftUI

struct PortfolioHeroView: View {
    let total: Money
    let quote: String
    let series: [Double]

    private var changeFraction: Double {
        guard let first = series.first, let last = series.last, first != 0 else { return 0 }
        return (last - first) / first
    }

    private var changeValue: Decimal {
        guard let first = series.first, let last = series.last else { return 0 }
        return Decimal(last - first)
    }

    private var isNegative: Bool { changeFraction < 0 }

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Total balance")
                .font(.subheadline.weight(.medium))
                .foregroundStyle(Theme.textSecondary)

            Text(Formatting.currency(total, code: quote))
                .font(.system(size: 44, weight: .bold, design: .rounded))
                .foregroundStyle(Theme.textPrimary)
                .monospacedDigit()
                .contentTransition(.numericText())
                .animation(Motion.ticker, value: total)
                .lineLimit(1)
                .minimumScaleFactor(0.6)

            HStack(spacing: 6) {
                Image(systemName: isNegative ? "arrow.down.right" : "arrow.up.right")
                    .font(.caption.weight(.bold))
                Text(Formatting.signedCurrency(changeValue, code: quote))
                Text("(\(Formatting.signedPercent(changeFraction)))")
                Text("today")
                    .foregroundStyle(Theme.textSecondary)
            }
            .font(.subheadline.weight(.semibold))
            .monospacedDigit()
            .foregroundStyle(Theme.changeColor(for: isNegative))
            .contentTransition(.numericText())
            .animation(Motion.ticker, value: changeFraction)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}
