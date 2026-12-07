import LedgerKit
import SwiftUI

struct PortfolioRow: View {
    let position: Position
    @Environment(AppModel.self) private var model

    private var symbol: String { model.market.symbol(position.assetId) }
    private var name: String { model.market.asset(position.assetId)?.name ?? symbol }

    private var series: [Double] {
        model.market.history(for: position.assetId, range: .day).map {
            NSDecimalNumber(decimal: $0.price).doubleValue
        }
    }

    private var changeFraction: Double {
        guard let first = series.first, let last = series.last, first != 0 else { return 0 }
        return (last - first) / first
    }

    var body: some View {
        HStack(spacing: 14) {
            AssetAvatar(symbol: symbol, size: 44)

            VStack(alignment: .leading, spacing: 3) {
                Text(name)
                    .font(.body.weight(.semibold))
                    .foregroundStyle(Theme.textPrimary)
                    .lineLimit(1)
                Text("\(Formatting.amount(position.amount, maxFractionDigits: 6)) \(symbol)")
                    .font(.footnote)
                    .foregroundStyle(Theme.textSecondary)
            }

            Spacer(minLength: 8)

            Sparkline(
                values: series, lineColor: Theme.changeColor(for: changeFraction < 0),
                lineWidth: 1.6
            )
            .frame(width: 52, height: 28)

            VStack(alignment: .trailing, spacing: 3) {
                Text(Formatting.currency(position.value, code: position.quote))
                    .font(.body.weight(.semibold).monospacedDigit())
                    .foregroundStyle(Theme.textPrimary)
                    .contentTransition(.numericText())
                Text(Formatting.signedPercent(changeFraction))
                    .font(.footnote.weight(.medium).monospacedDigit())
                    .foregroundStyle(Theme.changeColor(for: changeFraction < 0))
            }
        }
        .padding(.vertical, 12)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
        .accessibilityLabel(
            "\(name), \(Formatting.currency(position.value, code: position.quote)), \(Formatting.signedPercent(changeFraction))"
        )
    }
}
