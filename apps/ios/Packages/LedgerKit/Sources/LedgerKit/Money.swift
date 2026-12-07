import Foundation

public struct Money: Sendable, Hashable, Comparable, CustomStringConvertible, Codable {
    public let amount: Decimal

    public init(_ amount: Decimal) {
        self.amount = amount
    }

    public init(from decoder: any Decoder) throws {
        let container = try decoder.singleValueContainer()
        let raw = try container.decode(String.self)
        guard let value = Money.parse(raw) else {
            throw DecodingError.dataCorruptedError(
                in: container, debugDescription: "not a decimal \(raw)")
        }
        self.amount = value
    }

    private static func parse(_ raw: String) -> Decimal? {
        let trimmed = raw.trimmingCharacters(in: .whitespaces)
        guard trimmed.wholeMatch(of: /-?\d+(\.\d+)?/) != nil else { return nil }
        return Decimal(string: trimmed, locale: posix)
    }

    public func encode(to encoder: any Encoder) throws {
        var container = encoder.singleValueContainer()
        try container.encode(description)
    }

    public init?(string: String) {
        guard let value = Money.parse(string) else { return nil }
        self.amount = value
    }

    public static let zero = Money(.zero)
    public var isZero: Bool { amount.isZero }
    public var isNegative: Bool { amount < .zero }

    public var description: String {
        NSDecimalNumber(decimal: amount).description(withLocale: posix)
    }

    public static func < (lhs: Money, rhs: Money) -> Bool { lhs.amount < rhs.amount }
    public static func + (lhs: Money, rhs: Money) -> Money { Money(lhs.amount + rhs.amount) }
    public static func - (lhs: Money, rhs: Money) -> Money { Money(lhs.amount - rhs.amount) }
}
private let posix = Locale(identifier: "en_US_POSIX")
