import Foundation

public struct APIEnvironment: Sendable {
    public let baseURL: URL

    public init(baseURL: URL) {
        self.baseURL = baseURL
    }

    public static let localSimulator = APIEnvironment(
        baseURL: URL(string: "http://localhost:8080")!)

    public var websocketScheme: String {
        baseURL.scheme == "https" ? "wss" : "ws"
    }
}
