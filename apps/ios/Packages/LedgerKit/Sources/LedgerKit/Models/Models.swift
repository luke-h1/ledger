import Foundation

public struct User: Codable, Sendable, Identifiable, Hashable {
    public let id: String
    public let email: String
    public let displayName: String
    public let scope: String

    public var isAdmin: Bool { scope == "admin" }
}

public struct Session: Codable, Sendable, Hashable {
    public let accessToken: String
    public let tokenType: String
    public let expiresIn: Int
    public let user: User
}

public struct Asset: Codable, Sendable, Identifiable, Hashable {
    public let id: String
    public let symbol: String
    public let name: String
    public let decimals: Int
    public let model: String?
    public let supplyCap: String?
    public let confirmations: Int?
    public let mintedTotal: String?
}

public struct Balance: Codable, Sendable, Identifiable, Hashable {
    public let accountId: String
    public let assetId: String
    public let amount: Money
    public let sequence: Int64
    public let userId: String?

    public var id: String { accountId + ":" + assetId }
}

public struct Transfer: Codable, Sendable, Identifiable, Hashable {
    public let id: String
    public let userId: String?
    public let assetId: String
    public let amount: Money
    public let kind: String?
    public let sequence: Int64
    public let createdAt: String?
    public let fromAccountId: String?
    public let toAccountId: String?
    public let idempotencyKey: String?

    public var date: Date? { createdAt.flatMap(parseTimestamp) }
}

public struct JournalEntry: Codable, Sendable, Identifiable, Hashable {
    public let id: String
    public let sequence: Int64
    public let transferId: String?
    public let accountId: String
    public let assetId: String
    public let amount: Money
    public let createdAt: String?
    public let counterpartyUserId: String?

    public var date: Date? { createdAt.flatMap(parseTimestamp) }
}

public struct Price: Codable, Sendable, Identifiable, Hashable {
    public let assetId: String
    public let quote: String
    public let price: Money
    public let asOf: String?

    public var id: String { assetId }
    public var date: Date? { asOf.flatMap(parseTimestamp) }
}

public struct Position: Codable, Sendable, Identifiable, Hashable {
    public let assetId: String
    public let amount: Money
    public let price: Money
    public let quote: String
    public let value: Money

    public var id: String { assetId }
}

public struct Withdrawal: Codable, Sendable, Identifiable, Hashable {
    public let id: String
    public let userId: String?
    public let assetId: String
    public let amount: Money
    public let destAddress: String
    public let status: String
    public let txId: String?
    public let createdAt: String?
    public let updatedAt: String?
    public let fee: Money?
}

public struct Deposit: Codable, Sendable, Identifiable, Hashable {
    public let id: String
    public let userId: String?
    public let assetId: String
    public let txId: String
    public let outputIndex: Int?
    public let address: String
    public let amount: Money
    public let status: String
    public let confirmations: Int?
    public let ledgerSequence: Int64?
}

public struct LedgerDocument: Codable, Sendable, Identifiable, Hashable {
    public let id: String
    public let userId: String?
    public let type: String
    public let period: String
    public let status: String
    public let sha256: String?
    public let sequence: Int64?
    public let createdAt: String?
}

public struct UserEvent: Codable, Sendable, Identifiable, Hashable {
    public let id: String
    public let userId: String?
    public let sequence: Int64
    public let type: String
    public let payloadJson: String?
    public let createdAt: String?

    public var date: Date? { createdAt.flatMap(parseTimestamp) }
}

public func parseTimestamp(_ raw: String) -> Date? {
    if let date = try? Date(raw, strategy: isoFractional) { return date }
    return try? Date(raw, strategy: isoPlain)
}

private let isoFractional = Date.ISO8601FormatStyle(includingFractionalSeconds: true)
private let isoPlain = Date.ISO8601FormatStyle()
