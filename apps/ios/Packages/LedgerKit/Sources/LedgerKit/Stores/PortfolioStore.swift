import Foundation
import Observation

@MainActor
@Observable
public final class PortfolioStore {
    public private(set) var positions: [Position] = []
    public private(set) var balances: [Balance] = []
    public private(set) var isLoading = false
    public private(set) var hasLoaded = false
    public var errorMessage: String?

    private let api: APIClient
    private var reloadTask: Task<Void, Never>?

    public init(api: APIClient) {
        self.api = api
    }

    public var totalValue: Money {
        positions.reduce(Money.zero) { $0 + $1.value }
    }

    public var quote: String { positions.first?.quote ?? "USD" }

    public func position(for assetId: String) -> Position? {
        positions.first { $0.assetId == assetId }
    }

    public func balance(for assetId: String) -> Money {
        balances.first { $0.assetId == assetId }?.amount ?? .zero
    }

    public func load(showSpinner: Bool = true) async {
        if showSpinner, !hasLoaded { isLoading = true }
        defer {
            isLoading = false
            hasLoaded = true
        }
        async let positionsResult = api.portfolio()
        async let balancesResult = api.balances()
        do {
            let (positions, balances) = try await (positionsResult, balancesResult)
            self.positions = positions.sorted { $0.value > $1.value }
            self.balances = balances
            errorMessage = nil
        } catch let error as APIError {
            errorMessage = error.message
        } catch is CancellationError {
        } catch {
            errorMessage = "Could not load your portfolio."
        }
    }

    #if DEBUG
        public func seed(positions: [Position], balances: [Balance]) {
            self.positions = positions.sorted { $0.value > $1.value }
            self.balances = balances
            hasLoaded = true
        }
    #endif

    func handle(_ event: UserEvent) {
        switch event.type {
        case "ledger.transfer", "ledger.mint", "withdrawal.settled", "deposit.confirmed",
            "deposit.credited":
            scheduleReload()
        default:
            break
        }
    }

    private func scheduleReload() {
        reloadTask?.cancel()
        reloadTask = Task { [weak self] in
            try? await Task.sleep(nanoseconds: 350_000_000)
            guard !Task.isCancelled else { return }
            await self?.load(showSpinner: false)
        }
    }
}
