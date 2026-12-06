import Foundation
import Observation

@MainActor
@Observable
public final class AppModel {
    public let client: LedgerClient
    public let session: SessionStore
    public let portfolio: PortfolioStore
    public let market: MarketStore
    public let activity: ActivityStore

    public private(set) var connection: ConnectionState = .disconnected

    private var pumps: [Task<Void, Never>] = []

    public init(environment: APIEnvironment = .localSimulator) {
        let client = LedgerClient(environment: environment)
        self.client = client
        session = SessionStore(client: client)
        portfolio = PortfolioStore(api: client.api)
        market = MarketStore(api: client.api)
        activity = ActivityStore(api: client.api)
    }

    public func start() async {
        startPumps()
        await session.bootstrap()
    }

    public func loadSignedInData() async {
        async let portfolioLoad: Void = portfolio.load()
        async let marketLoad: Void = market.load()
        async let activityLoad: Void = activity.loadFirst()
        _ = await (portfolioLoad, marketLoad, activityLoad)
        market.startPolling()
    }

    public func handleSignOut() {
        market.stopPolling()
    }

    #if DEBUG
        /// launched with `--demo`.
        public func seedDemo() {
            session.seedSignedIn(DemoData.user)
            market.seed(assets: DemoData.assets, prices: DemoData.prices)
            portfolio.seed(positions: DemoData.positions, balances: DemoData.balances)
            activity.seed(DemoData.transfers)
            connection = .connected
        }
    #endif

    private func startPumps() {
        guard pumps.isEmpty else { return }
        pumps.append(
            Task { [weak self, events = client.events.events] in
                for await event in events {
                    guard let self else { return }
                    self.portfolio.handle(event)
                    self.activity.handle(event)
                }
            })
        pumps.append(
            Task { [weak self, states = client.events.state] in
                for await state in states {
                    guard let self else { return }
                    self.connection = state
                }
            })
    }
}
