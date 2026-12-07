import Foundation
import LedgerAPI

typealias WireSchemas = Components.Schemas

protocol WireBacked: Sendable {
    associatedtype Source: Decodable & Sendable
    init(wire: Source) throws
}

extension WireBacked {
    static func decode(_ data: Data) throws -> Self {
        try Self(wire: JSONDecoder().decode(Source.self, from: data))
    }
}

struct WireList<Element: Decodable & Sendable>: Decodable, Sendable {
    let data: [Element]
    let pagination: WireSchemas.Pagination?
}

private func money(_ raw: String?) throws -> Money {
    guard let value = Money(string: raw ?? "0") else {
        throw APIError.decoding("not a decimal \(raw ?? "")")
    }
    return value
}

extension User: WireBacked {
    init(wire: WireSchemas.UserBody) {
        self.init(
            id: wire.id, email: wire.email, displayName: wire.displayName, scope: wire.scope)
    }
}

extension Session: WireBacked {
    init(wire: WireSchemas.SessionBody) {
        self.init(
            accessToken: wire.accessToken, tokenType: wire.tokenType, expiresIn: Int(wire.expiresIn),
            user: User(wire: wire.user))
    }
}

extension Pagination {
    init(wire: WireSchemas.Pagination) {
        self.init(
            style: wire.style, limit: wire.limit, nextCursor: wire.nextCursor,
            hasMore: wire.hasMore, page: wire.page, totalCount: wire.totalCount,
            totalPages: wire.totalPages)
    }
}

extension Asset: WireBacked {
    init(wire: WireSchemas.Asset) {
        self.init(
            id: wire.id ?? "", symbol: wire.symbol ?? "", name: wire.name ?? "",
            decimals: Int(wire.decimals ?? 0), model: wire.model, supplyCap: wire.supplyCap,
            confirmations: wire.confirmations.map(Int.init), mintedTotal: wire.mintedTotal)
    }
}

extension Balance: WireBacked {
    init(wire: WireSchemas.Balance) throws {
        self.init(
            accountId: wire.accountId ?? "", assetId: wire.assetId ?? "",
            amount: try money(wire.amount), sequence: wire.sequence ?? 0, userId: wire.userId)
    }
}

extension Transfer: WireBacked {
    init(wire: WireSchemas.Transfer) throws {
        self.init(
            id: wire.id ?? "", userId: wire.userId, assetId: wire.assetId ?? "",
            amount: try money(wire.amount), kind: wire.kind, sequence: wire.sequence ?? 0,
            createdAt: wire.createdAt, fromAccountId: wire.fromAccountId,
            toAccountId: wire.toAccountId, idempotencyKey: wire.idempotencyKey)
    }
}

extension JournalEntry: WireBacked {
    init(wire: WireSchemas.JournalEntry) throws {
        self.init(
            id: wire.id ?? "", sequence: wire.sequence ?? 0, transferId: wire.transferId,
            accountId: wire.accountId ?? "", assetId: wire.assetId ?? "",
            amount: try money(wire.amount), createdAt: wire.createdAt,
            counterpartyUserId: wire.counterpartyUserId)
    }
}

extension Price: WireBacked {
    init(wire: WireSchemas.Price) throws {
        self.init(
            assetId: wire.assetId, quote: wire.quote, price: try money(wire.price),
            asOf: wire.asOf)
    }
}

extension Withdrawal: WireBacked {
    init(wire: WireSchemas.Withdrawal) throws {
        self.init(
            id: wire.id ?? "", userId: wire.userId, assetId: wire.assetId ?? "",
            amount: try money(wire.amount), destAddress: wire.destAddress ?? "",
            status: wire.status ?? "", txId: wire.txId, createdAt: wire.createdAt,
            updatedAt: wire.updatedAt, fee: try wire.fee.map { try money($0) })
    }
}

extension Deposit: WireBacked {
    init(wire: WireSchemas.Deposit) throws {
        self.init(
            id: wire.id ?? "", userId: wire.userId, assetId: wire.assetId ?? "",
            txId: wire.txId ?? "", outputIndex: wire.outputIndex.map(Int.init),
            address: wire.address ?? "", amount: try money(wire.amount), status: wire.status ?? "",
            confirmations: wire.confirmations.map(Int.init), ledgerSequence: wire.ledgerSequence)
    }
}

extension LedgerDocument: WireBacked {
    init(wire: WireSchemas.Document) {
        self.init(
            id: wire.id ?? "", userId: wire.userId, type: wire._type ?? "",
            period: wire.period ?? "", status: wire.status ?? "", sha256: wire.sha256,
            sequence: wire.sequence, createdAt: wire.createdAt)
    }
}

extension UserEvent: WireBacked {
    init(wire: WireSchemas.UserEvent) {
        self.init(
            id: wire.id ?? "", userId: wire.userId, sequence: wire.sequence ?? 0,
            type: wire._type ?? "", payloadJson: wire.payloadJson, createdAt: wire.createdAt)
    }
}

extension TransferResult: WireBacked {
    init(wire: WireSchemas.TransferCreated) throws {
        self.init(transfer: try Transfer(wire: wire.transfer), replayed: wire.replayed)
    }
}

extension WithdrawalResult: WireBacked {
    init(wire: WireSchemas.WithdrawalResult) throws {
        self.init(withdrawal: try Withdrawal(wire: wire.withdrawal), replayed: wire.replayed)
    }
}

extension EventTicket: WireBacked {
    init(wire: WireSchemas.TicketResult) {
        self.init(ticket: wire.ticket, expiresIn: Int(wire.expiresIn))
    }
}
