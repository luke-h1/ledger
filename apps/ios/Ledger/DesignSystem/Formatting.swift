import Foundation
import LedgerKit

enum Formatting {
    static func currency(_ money: Money, code: String) -> String {
        money.amount.formatted(.currency(code: code).precision(.fractionLength(2)))
    }

    static func currency(_ value: Decimal, code: String) -> String {
        value.formatted(.currency(code: code).precision(.fractionLength(2)))
    }

    static func amount(_ money: Money, maxFractionDigits: Int = 8) -> String {
        money.amount.formatted(
            .number.precision(.fractionLength(0...maxFractionDigits)).grouping(.automatic))
    }

    static func signedPercent(_ fraction: Double) -> String {
        let sign = fraction > 0 ? "+" : ""
        return sign + fraction.formatted(.percent.precision(.fractionLength(2)))
    }

    static func signedCurrency(_ value: Decimal, code: String) -> String {
        let sign = value > 0 ? "+" : ""
        return sign + currency(value, code: code)
    }
}
