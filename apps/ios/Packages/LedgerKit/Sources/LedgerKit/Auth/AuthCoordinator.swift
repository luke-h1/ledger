import Foundation

public enum AuthEvent: Sendable {
    case signedIn(User)
    case signedOut
}

public actor AuthCoordinator {
    private let http: HTTPClient
    private let keychain: KeychainStore
    private let account = "session"

    private var accessToken: String?
    private var currentUser: User?
    private var refreshTask: Task<Bool, Never>?

    private let (eventStream, eventContinuation) = AsyncStream.makeStream(of: AuthEvent.self)
    public nonisolated var events: AsyncStream<AuthEvent> { eventStream }

    init(http: HTTPClient, keychain: KeychainStore) {
        self.http = http
        self.keychain = keychain
    }

    func token() -> String? { accessToken }
    func user() -> User? { currentUser }

    @discardableResult
    func restore() -> User? {
        guard let data = keychain.data(for: account),
            let persisted = try? JSONDecoder().decode(PersistedSession.self, from: data)
        else {
            return nil
        }
        accessToken = persisted.accessToken
        currentUser = persisted.user
        if let refresh = persisted.refreshToken {
            restoreRefreshCookie(value: refresh, expires: persisted.refreshExpiresAt)
        }
        return persisted.user
    }

    public func login(email: String, password: String) async throws -> User {
        try await authenticate(
            path: "/v1/auth/login", body: Credentials(email: email, password: password))
    }

    public func signup(email: String, password: String, displayName: String?) async throws -> User {
        try await authenticate(
            path: "/v1/auth/signup",
            body: SignupBody(email: email, password: password, displayName: displayName))
    }

    public func stepUp(code: String) async throws -> User {
        try await authenticate(path: "/v1/auth/step-up", body: CodeBody(code: code))
    }

    public func logout() async {
        _ = try? await http.send(
            HTTPRequest(method: "POST", path: "/v1/auth/logout", headers: bearer()))
        accessToken = nil
        currentUser = nil
        keychain.remove(account)
        clearRefreshCookie()
        eventContinuation.yield(.signedOut)
    }

    @discardableResult
    public func refresh() async -> Bool {
        if let inFlight = refreshTask { return await inFlight.value }

        let task = Task { () -> Bool in
            do {
                _ = try await self.performSession(
                    path: "/v1/auth/refresh", body: Optional<Credentials>.none)
                return true
            } catch {
                self.accessToken = nil
                self.currentUser = nil
                self.keychain.remove(self.account)
                self.clearRefreshCookie()
                self.eventContinuation.yield(.signedOut)
                return false
            }
        }
        refreshTask = task
        let result = await task.value
        refreshTask = nil
        return result
    }

    private func authenticate(path: String, body: some Encodable) async throws -> User {
        let session = try await performSession(path: path, body: body)
        eventContinuation.yield(.signedIn(session.user))
        return session.user
    }

    @discardableResult
    private func performSession(path: String, body: (some Encodable)?) async throws -> Session {
        var request = HTTPRequest(method: "POST", path: path)
        if let body { request.body = try JSONCoding.encoder().encode(body) }
        let (data, response) = try await http.send(request)
        guard (200...299).contains(response.statusCode) else {
            throw Self.problem(data: data, status: response.statusCode)
        }
        let session = try JSONCoding.decoder().decode(Session.self, from: data)
        accessToken = session.accessToken
        currentUser = session.user
        persist()
        return session
    }

    private func persist() {
        guard let accessToken, let currentUser else { return }
        let cookie = captureRefreshCookie()
        let persisted = PersistedSession(
            accessToken: accessToken,
            user: currentUser,
            refreshToken: cookie?.value,
            refreshExpiresAt: cookie?.expiresDate
        )
        if let data = try? JSONEncoder().encode(persisted) {
            keychain.set(data, for: account)
        }
    }

    func bearer() -> [String: String] {
        guard let accessToken else { return [:] }
        return ["Authorization": "Bearer \(accessToken)"]
    }

    static func problem(data: Data, status: Int) -> APIError {
        if let p = try? JSONCoding.decoder().decode(ProblemDetails.self, from: data) {
            return APIError(
                status: p.status ?? status, title: p.title ?? "Error", detail: p.detail ?? "",
                type: p.type)
        }
        return APIError(status: status, title: "Error", detail: "")
    }

    /// MARK: cookies
    private var cookieStorage: HTTPCookieStorage {
        http.session.configuration.httpCookieStorage ?? .shared
    }

    private func captureRefreshCookie() -> HTTPCookie? {
        cookieStorage.cookies(for: http.environment.baseURL)?.first { $0.name == "refresh_token" }
    }
    private func restoreRefreshCookie(value: String, expires: Date?) {
        guard let host = http.environment.baseURL.host else { return }
        var props: [HTTPCookiePropertyKey: Any] = [
            .name: "refresh_token",
            .value: value,
            .domain: host,
            .path: "/v1/auth",
        ]
        if let expires { props[.expires] = expires }
        if let cookie = HTTPCookie(properties: props) {
            cookieStorage.setCookie(cookie)
        }
    }

    private func clearRefreshCookie() {
        if let cookie = captureRefreshCookie() { cookieStorage.deleteCookie(cookie) }
    }
}

private struct Credentials: Encodable {
    let email: String
    let password: String
}
private struct SignupBody: Encodable {
    let email: String
    let password: String
    let displayName: String?
}
private struct CodeBody: Encodable { let code: String }
