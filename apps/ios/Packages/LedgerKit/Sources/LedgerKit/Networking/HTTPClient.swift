import Foundation

struct HTTPRequest: Sendable {
    var method: String = "GET"
    var path: String
    var query: [URLQueryItem] = []
    var body: Data? = nil
    var headers: [String: String] = [:]

    var isReplayable: Bool {
        method == "GET" || method == "HEAD"
            || headers.keys.contains {
                $0.caseInsensitiveCompare("Idempotency-Key") == .orderedSame
            }
    }
}

final class HTTPClient: Sendable {
    let environment: APIEnvironment
    let session: URLSession

    init(environment: APIEnvironment, session: URLSession = HTTPClient.makeSession()) {
        self.environment = environment
        self.session = session
    }

    static func makeSession() -> URLSession {
        let config = URLSessionConfiguration.default
        config.httpCookieAcceptPolicy = .always
        config.httpShouldSetCookies = true
        config.httpCookieStorage = .shared
        config.waitsForConnectivity = true
        config.timeoutIntervalForRequest = 20

        return URLSession(configuration: config)
    }

    func send(_ request: HTTPRequest) async throws -> (Data, HTTPURLResponse) {
        var components = URLComponents(
            url: environment.baseURL.appendingPathComponent(request.path),
            resolvingAgainstBaseURL: false)!

        if !request.query.isEmpty { components.queryItems = request.query }
        guard let url = components.url else { throw APIError.transport }

        var urlRequest = URLRequest(url: url)
        urlRequest.httpMethod = request.method
        urlRequest.httpBody = request.body
        if request.body != nil {
            urlRequest.setValue("application/json", forHTTPHeaderField: "Content-Type")
        }

        for (key, value) in request.headers {
            urlRequest.setValue(value, forHTTPHeaderField: key)
        }

        let attempts = request.isReplayable ? 3 : 1
        var lastError: Error = APIError.transport

        for attempt in 0..<attempts {
            do {
                let (data, response) = try await session.data(for: urlRequest)
                guard let http = response as? HTTPURLResponse else { throw APIError.transport }

                if attempt < attempts - 1, Self.isTransient(http.statusCode) {
                    try await Task.sleep(
                        nanoseconds: Self.backoff(
                            attempt, retryAfter: http.value(forHTTPHeaderField: "Retry-After")))
                    continue
                }
                return (data, http)
            } catch is CancellationError {
                throw CancellationError()
            } catch {
                lastError = error
                if attempt == attempts - 1 { break }
                try? await Task.sleep(nanoseconds: Self.backoff(attempt, retryAfter: nil))
            }
        }
        throw lastError
    }

    private static func isTransient(_ status: Int) -> Bool {
        status == 408 || status == 429 || status >= 500
    }

    private static func backoff(_ attempt: Int, retryAfter: String?) -> UInt64 {
        var capMs = min(400, 25 * (1 << attempt))
        if let hint = retryAfter, let seconds = Int(hint), (1...2).contains(seconds) {
            capMs = seconds * 1000
        }

        let jitter = Int.random(in: 0...capMs)
        return UInt64(jitter) * 1_000_000
    }
}
