import LedgerKit
import SwiftUI

struct SendAmountView: View {
    @Binding var assetId: String
    @Binding var amountText: String
    let onReview: () -> Void

    @Environment(AppModel.self) private var model

    private var symbol: String { model.market.symbol(assetId) }
    private var available: Money { model.portfolio.balance(for: assetId) }
    private var amount: Money { Money(string: amountText) ?? .zero }
    private var price: Decimal { model.market.price(assetId)?.price.amount ?? 0 }
    private var quote: String { model.market.price(assetId)?.quote ?? model.portfolio.quote }

    private var fiatValue: Decimal { amount.amount * price }
    private var exceedsBalance: Bool { amount > available }
    private var canReview: Bool { !amount.isZero && !exceedsBalance }

    private var heldAssets: [String] {
        let held = model.portfolio.positions.map(\.assetId)
        return held.isEmpty ? model.market.assets.map(\.id) : held
    }

    var body: some View {
        VStack(spacing: 20) {
            Spacer(minLength: 0)
            amountDisplay
            Spacer(minLength: 0)
            balanceRow
            NumericKeypad(text: $amountText)
            PrimaryButton(
                title: "Review", systemImage: "arrow.right", isEnabled: canReview, action: onReview)
        }
        .padding(.horizontal, 20)
        .padding(.bottom, 12)
        .background(AuroraBackground())
    }

    private var amountDisplay: some View {
        VStack(spacing: 10) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(amountText.isEmpty ? "0" : amountText)
                    .font(.system(size: 64, weight: .bold, design: .rounded))
                    .foregroundStyle(exceedsBalance ? Theme.negative : Theme.textPrimary)
                    .contentTransition(.numericText())
                    .animation(Motion.snappy, value: amountText)
                    .lineLimit(1)
                    .minimumScaleFactor(0.4)
                Text(symbol)
                    .font(.title2.weight(.semibold))
                    .foregroundStyle(Theme.textSecondary)
            }
            Text(Formatting.currency(fiatValue, code: quote))
                .font(.headline.monospacedDigit())
                .foregroundStyle(Theme.textSecondary)
                .contentTransition(.numericText())
                .animation(Motion.snappy, value: fiatValue)
        }
    }

    private var balanceRow: some View {
        HStack(spacing: 12) {
            Menu {
                ForEach(heldAssets, id: \.self) { id in
                    Button {
                        assetId = id
                        amountText = ""
                    } label: {
                        Label(model.market.symbol(id), systemImage: id == assetId ? "checkmark" : "")
                    }
                }
            } label: {
                HStack(spacing: 10) {
                    AssetAvatar(symbol: symbol, size: 28)
                    VStack(alignment: .leading, spacing: 1) {
                        Text(symbol)
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(Theme.textPrimary)
                        Text(
                            exceedsBalance
                                ? "Exceeds balance"
                                : "\(Formatting.amount(available, maxFractionDigits: 6)) available"
                        )
                        .font(.caption)
                        .foregroundStyle(exceedsBalance ? Theme.negative : Theme.textSecondary)
                    }
                    Image(systemName: "chevron.down")
                        .font(.caption.weight(.bold))
                        .foregroundStyle(Theme.textTertiary)
                }
                .padding(.leading, 8)
                .padding(.trailing, 14)
                .padding(.vertical, 8)
                .glassEffect(.regular.tint(Theme.glassTint).interactive(), in: .capsule)
            }

            Spacer()

            Button("Max") {
                amountText = available.isZero ? "" : available.description
            }
            .font(.footnote.weight(.bold))
            .buttonStyle(.glass)
        }
        .animation(Motion.snappy, value: exceedsBalance)
    }
}
