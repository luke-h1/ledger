import Foundation

enum JSONCoding {
    static func decoder() -> JSONDecoder {
        let d = JSONDecoder()
        d.keyDecodingStrategy = .convertFromSnakeCase
        return d
    }

    static func encoder() -> JSONEncoder {
        let e = JSONEncoder()
        e.keyEncodingStrategy = .convertToSnakeCase
        return e
    }
}

public struct Page<Item: Decodable & Sendable>: Decodable, Sendable {
    public let data: [Item]
    public let pagination: Pagination?
}

public struct Pagination: Decodable, Sendable {
    public let style: String?
    public let limit: Int?
    public let nextCursor: String?
    public let hasMore: Bool?
    public let page: Int?
    public let totalCount: Int?
    public let totalPages: Int?
}

struct DataEnvolope<Item: Decodable & Sendable>: Decodable, Sendable {
    let data: [Item]
}
