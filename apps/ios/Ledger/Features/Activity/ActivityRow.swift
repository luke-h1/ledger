import LedgerKit
import SwiftUI

struct ActivityRow: View {
    let transfer: Transfer
    @Environment(AppModel.self) private var model

    private var symbol: String { model.market.symbol(transfer.assetId) }
    private var isMint: Bool { transfer.kind?.lowercased().contains("mint") == true }
    private var isOutgoing: Bool { transfer.amount.isNegative && !isMint }

    private var title: String {
        if isMint { return "Minted" }
        return isOutgoing ? "Sent" : "Received"
    }

    private var tint: Color {
        isOutgoing ? Theme.textPrimary : Theme.positive
    }

    private var signedAmount: String {
        let sign = isOutgoing ? "-" : "+"
        let magnitude =
            transfer.amount.isNegative ? Money(transfer.amount.amount * -1) : transfer.amount
        return "\(sign)\(Formatting.amount(magnitude, maxFractionDigits: 6)) \(symbol)"
    }

    private var subtitle: String {
        if let date = transfer.date {
            return date.formatted(date: .omitted, time: .shortened)
        }
        return symbol
    }

    var body: some View {
        HStack(spacing: 14) {
            AssetAvatar(symbol: symbol, size: 44)
                .overlay(alignment: .bottomTrailing) {
                    Image(systemName: isOutgoing ? "arrow.up" : "arrow.down")
                        .font(.system(size: 9, weight: .bold))
                        .foregroundStyle(isOutgoing ? Theme.textPrimary : Theme.positive)
                        .frame(width: 18, height: 18)
                        .background(Theme.background, in: .circle)
                        .offset(x: 3, y: 3)
                }

            VStack(alignment: .leading, spacing: 3) {
                Text("\(title) \(symbol)")
                    .font(.body.weight(.semibold))
                    .foregroundStyle(Theme.textPrimary)
                Text(subtitle)
                    .font(.footnote)
                    .foregroundStyle(Theme.textSecondary)
            }

            Spacer(minLength: 8)

            Text(signedAmount)
                .font(.body.weight(.semibold).monospacedDigit())
                .foregroundStyle(tint)
        }
        .padding(.vertical, 12)
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(title) \(signedAmount), \(subtitle)")
    }
}
