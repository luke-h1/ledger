import Foundation

public struct APIError: Error, Sendable, Equatable {
    public let status: Int
    public let title: String
    public let detail: String
    public let type: String?

    public init(status: Int, title: String, detail: String, type: String? = nil) {
        self.status = status
        self.title = title
        self.detail = detail
        self.type = type
    }

    /// true when TOTP would unblock call
    public var needsStepUp: Bool {
        status == 403 && detail.lowercased().contains("step")
    }

    public var isUnauthorized: Bool { status == 401 }

    public var message: String { detail.isEmpty ? title : detail }

    static let transport = APIError(status: -1, title: "Network", detail: "Could not reach server")

    static func decoding(_ underlying: String) -> APIError {
        APIError(status: -2, title: "Unexpected response", detail: underlying)
    }
}

struct ProblemDetails: Decodable {
    let type: String?
    let title: String?
    let status: Int?
    let detail: String?
}
