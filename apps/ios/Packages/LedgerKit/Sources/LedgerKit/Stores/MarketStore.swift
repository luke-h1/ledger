import Foundation
import Observation

@MainActor
@Observable
public final class MarketStore {
    public private(set) var assets: [Asset] = []
    public private(set) var prices: [String: Price] = [:]
    public private(set) var hasLoaded = false

    private let api: APIClient
    private var pollTask: Task<Void, Never>?

    public init(api: APIClient) {
        self.api = api
    }

    public func asset(_ id: String) -> Asset? { assets.first { $0.id == id } }
    public func price(_ id: String) -> Price? { prices[id] }

    public func symbol(_ assetId: String) -> String {
        asset(assetId)?.symbol ?? assetId.uppercased()
    }

    public func load() async {
        async let assetsResult = try? api.assets()
        async let pricesResult = try? api.prices()
        let (assets, prices) = await (assetsResult, pricesResult)
        if let assets { self.assets = assets }
        if let prices {
            self.prices = Dictionary(
                prices.map { ($0.assetId, $0) }, uniquingKeysWith: { _, b in b })
        }
        hasLoaded = true
    }

    #if DEBUG
        public func seed(assets: [Asset], prices: [Price]) {
            self.assets = assets
            self.prices = Dictionary(
                prices.map { ($0.assetId, $0) }, uniquingKeysWith: { _, b in b })
            hasLoaded = true
        }
    #endif

    public func history(for assetId: String, range: PriceRange) -> [PricePoint] {
        let current = price(assetId)?.price.amount ?? 1
        return PriceHistory.series(assetId: assetId, current: current, range: range)
    }

    public func syntheticSeries(id: String, current: Decimal, range: PriceRange) -> [PricePoint] {
        PriceHistory.series(assetId: id, current: max(current, 1), range: range)
    }

    public func startPolling(every seconds: UInt64 = 15) {
        guard pollTask == nil else { return }
        pollTask = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(nanoseconds: seconds * 1_000_000_000)
                guard let self, !Task.isCancelled else { return }
                if let prices = try? await self.api.prices() {
                    self.prices = Dictionary(
                        prices.map { ($0.assetId, $0) }, uniquingKeysWith: { _, b in b })
                }
            }
        }
    }

    public func stopPolling() {
        pollTask?.cancel()
        pollTask = nil
    }
}
