import Foundation

public struct PricePoint: Sendable, Identifiable, Hashable {
    public let date: Date
    public let price: Decimal
    public var id: Date { date }
}

public enum PriceRange: String, CaseIterable, Sendable, Identifiable {
    case hour = "1H"
    case day = "1D"
    case week = "1W"
    case month = "1M"
    case year = "1Y"

    public var id: String { rawValue }

    var sampleCount: Int {
        switch self {
        case .hour: return 60
        case .day: return 96
        case .week: return 84
        case .month: return 90
        case .year: return 120
        }
    }

    var span: TimeInterval {
        switch self {
        case .hour: return 3600
        case .day: return 86_400
        case .week: return 7 * 86_400
        case .month: return 30 * 86_400
        case .year: return 365 * 86_400
        }
    }
}

/// emulated price history
enum PriceHistory {
    static func series(assetId: String, current: Decimal, range: PriceRange, now: Date = .now)
        -> [PricePoint]
    {
        let count = range.sampleCount
        guard count > 1 else { return [PricePoint(date: now, price: current)] }

        var rng = SplitMix64(seed: seed(assetId: assetId, range: range))
        var walk: [Double] = [0]
        var value = 0.0
        let volatility = 0.015
        for _ in 1..<count {
            value += (rng.nextUnit() - 0.5) * 2 * volatility
            walk.append(value)
        }
        let currentDouble = NSDecimalNumber(decimal: current).doubleValue
        let last = walk.last ?? 0
        let step = range.span / Double(count - 1)
        return walk.enumerated().map { index, offset in
            let factor = 1 + (offset - last)
            let price = max(currentDouble * factor, currentDouble * 0.0001)
            let date = now.addingTimeInterval(-step * Double(count - 1 - index))
            return PricePoint(date: date, price: Decimal(price))
        }
    }

    private static func seed(assetId: String, range: PriceRange) -> UInt64 {
        stableHash(assetId + "|" + range.rawValue)
    }
}

private struct SplitMix64 {
    private var state: UInt64
    init(seed: UInt64) { state = seed }
    mutating func nextUnit() -> Double {
        state &+= 0x9E37_79B9_7F4A_7C15
        var z = state
        z = (z ^ (z >> 30)) &* 0xBF58_476D_1CE4_E5B9
        z = (z ^ (z >> 27)) &* 0x94D0_49BB_1331_11EB
        z = z ^ (z >> 31)
        return Double(z >> 11) / Double(1 << 53)
    }
}
