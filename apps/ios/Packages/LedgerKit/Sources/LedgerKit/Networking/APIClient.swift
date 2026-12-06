import Foundation

public final class APIClient: Sendable {
    let http: HTTPClient
    let auth: AuthCoordinator

    init(http: HTTPClient, auth: AuthCoordinator) {
        self.http = http
        self.auth = auth
    }

    func data(for request: HTTPRequest, authenticated: Bool = true) async throws -> Data {
        var request = request
        if authenticated {
            for (k, v) in await auth.bearer() { request.headers[k] = v }
        }

        var (data, response) = try await http.send(request)
        if response.statusCode == 401, authenticated, await auth.refresh() {
            for (k, v) in await auth.bearer() { request.headers[k] = v }
            (data, response) = try await http.send(request)
        }

        guard (200...299).contains(response.statusCode) else {
            throw AuthCoordinator.problem(data: data, status: response.statusCode)
        }
        return data
    }

    func decode<T: Decodable>(_ type: T.Type, for request: HTTPRequest, authenticated: Bool = true)
        async throws -> T
    {
        let data = try await data(for: request, authenticated: authenticated)
        do {
            return try JSONCoding.decoder().decode(T.self, from: data)
        } catch {
            throw APIError.decoding(String(describing: error))
        }
    }

    private func list<T: Decodable & Sendable>(_ type: T.Type, path: String, query: [URLQueryItem])
        async throws -> [T]
    {
        let data = try await data(for: HTTPRequest(path: path, query: query))
        let decoder = JSONCoding.decoder()
        if let page = try? decoder.decode(Page<T>.self, from: data) { return page.data }
        return try decoder.decode(DataEnvolope<T>.self, from: data).data
    }

    private func page<T: Decodable & Sendable>(_ type: T.Type, path: String, query: [URLQueryItem])
        async throws -> Page<T>
    {
        try await decode(Page<T>.self, for: HTTPRequest(path: path, query: query))
    }

    /// MARK - Profile

    public func me() async throws -> User {
        try await decode(User.self, for: HTTPRequest(path: "/v1/me"))
    }

    /// MARK - portfolio and balances
    public func balances() async throws -> [Balance] {
        try await list(Balance.self, path: "/v1/balances", query: [])
    }

    /// MARK - mark-to-market positions
    public func portfolio() async throws -> [Position] {
        let query = "{ portfolio { assetId amount price quote value } }"
        var request = HTTPRequest(method: "POST", path: "/v1/graphql")
        request.body = try JSONEncoder().encode(["query": query])
        request.headers["Idempotency-Key"] = UUID().uuidString
        let data = try await data(for: request)
        let response = try JSONCoding.decoder().decode(
            GraphQLResponse<PortfolioData>.self, from: data)
        return response.data?.portfolio ?? []
    }

    /// MARK - prices and assets
    public func prices() async throws -> [Price] {
        try await list(Price.self, path: "/v1/prices", query: [])
    }

    public func price(asset: String) async throws -> Price {
        try await decode(
            Price.self, for: HTTPRequest(path: "/v1/prices/\(asset)"), authenticated: false)
    }

    public func assets(page: Int = 1, limit: Int = 50) async throws -> [Asset] {
        try await list(
            Asset.self, path: "/v1/assets",
            query: [
                .init(name: "page", value: String(page)),
                .init(name: "limit", value: String(limit)),
            ])
    }

    /// MARK - trading activity
    public func transfers(cursor: String? = nil, limit: Int = 25) async throws -> Page<Transfer> {
        try await page(Transfer.self, path: "/v1/transfers", query: cursorQuery(cursor, limit))
    }

    public func entries(assetId: String? = nil, cursor: String? = nil, limit: Int = 25) async throws
        -> Page<JournalEntry>
    {
        var query = cursorQuery(cursor, limit)
        if let assetId { query.append(.init(name: "asset_id", value: assetId)) }
        return try await page(JournalEntry.self, path: "/v1/entries", query: query)
    }

    public func events(limit: Int = 50) async throws -> [UserEvent] {
        try await list(
            UserEvent.self, path: "/v1/events", query: [.init(name: "limit", value: String(limit))])
    }

    /// MARK - money movement
    public func createTransfer(
        assetId: String, amount: Money, toUserId: String, idempotencyKey: UUID = UUID()
    ) async throws -> TransferResult {
        try await mutate(
            path: "/v1/transfers", idempotencyKey: idempotencyKey,
            body: [
                "asset_id": assetId, "amount": amount.description, "to_user_id": toUserId,
            ], as: TransferResult.self)
    }

    public func faucet(assetId: String, amount: Money) async throws {
        var request = HTTPRequest(method: "POST", path: "/v1/faucet")
        request.body = try JSONEncoder().encode(["asset_id": assetId, "amount": amount.description])
        _ = try await data(for: request)
    }

    public func createWithdrawal(
        assetId: String, amount: Money, destAddress: String, idempotencyKey: UUID = UUID()
    ) async throws -> Withdrawal {
        let result = try await mutate(
            path: "/v1/withdrawals", idempotencyKey: idempotencyKey,
            body: [
                "asset_id": assetId, "amount": amount.description, "dest_address": destAddress,
            ], as: WithdrawalResult.self)
        return result.withdrawal
    }

    public func withdrawals(limit: Int = 50) async throws -> [Withdrawal] {
        try await list(
            Withdrawal.self, path: "/v1/withdrawals",
            query: [.init(name: "limit", value: String(limit))])
    }

    public func deposits(cursor: String? = nil, limit: Int = 25) async throws -> Page<Deposit> {
        try await page(Deposit.self, path: "/v1/deposits", query: cursorQuery(cursor, limit))
    }

    // MARK: - Devices & live events

    public func registerDevice(token: String, platform: String = "ios") async throws {
        var request = HTTPRequest(method: "POST", path: "/v1/devices")
        request.body = try JSONEncoder().encode(["platform": platform, "token": token])
        _ = try await data(for: request)
    }

    /// MARK - live ws events
    public func eventTicket() async throws -> EventTicket {
        try await decode(
            EventTicket.self, for: HTTPRequest(method: "POST", path: "/v1/events/ticket"))
    }

    /// MARK - helpers
    private func mutate<T: Decodable>(
        path: String, idempotencyKey: UUID, body: [String: String], as type: T.Type
    ) async throws -> T {
        var request = HTTPRequest(method: "POST", path: path)
        request.body = try JSONEncoder().encode(body)
        request.headers["Idempotency-Key"] = idempotencyKey.uuidString
        return try await decode(T.self, for: request)
    }

    private func cursorQuery(_ cursor: String?, _ limit: Int) -> [URLQueryItem] {
        var query: [URLQueryItem] = [.init(name: "limit", value: String(limit))]
        if let cursor { query.append(.init(name: "cursor", value: cursor)) }
        return query
    }
}

public struct TransferResult: Decodable, Sendable {
    public let transfer: Transfer
    public let replayed: Bool
}

struct WithdrawalResult: Decodable, Sendable {
    let withdrawal: Withdrawal
    let replayed: Bool
}

public struct EventTicket: Decodable, Sendable {
    public let ticket: String
    public let expiresIn: Int?
}

struct GraphQLResponse<T: Decodable & Sendable>: Decodable, Sendable {
    let data: T?
}

struct PortfolioData: Decodable, Sendable {
    let portfolio: [Position]
}
