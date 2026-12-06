import Foundation

public final class LedgerClient: Sendable {
    public let environment: APIEnvironment
    public let auth: AuthCoordinator
    public let api: APIClient
    public let events: EventService

    public init(environment: APIEnvironment = .localSimulator) {
        let session = HTTPClient.makeSession()
        let http = HTTPClient(environment: environment, session: session)
        let keychain = KeychainStore(service: "dev.ledger.ios.session")
        let auth = AuthCoordinator(http: http, keychain: keychain)
        let api = APIClient(http: http, auth: auth)
        self.environment = environment
        self.auth = auth
        self.api = api
        self.events = EventService(api: api, environment: environment, session: session)
    }
}
