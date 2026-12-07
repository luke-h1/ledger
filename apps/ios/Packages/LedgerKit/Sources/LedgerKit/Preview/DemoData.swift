#if DEBUG
    import Foundation

    public enum DemoData {
        public static let user = User(
            id: "8f1c2d34-aaaa-4bbb-8ccc-1234567890ab", email: "ada@ledger.dev", displayName: "Ada",
            scope: "user")

        public static let assets: [Asset] = [
            Asset(
                id: "btc", symbol: "BTC", name: "Bitcoin", decimals: 8, model: "utxo",
                supplyCap: "21000000", confirmations: 3, mintedTotal: "19650000"),
            Asset(
                id: "eth", symbol: "ETH", name: "Ethereum", decimals: 18, model: "account",
                supplyCap: nil, confirmations: 2, mintedTotal: "120000000"),
            Asset(
                id: "sol", symbol: "SOL", name: "Solana", decimals: 9, model: "account",
                supplyCap: nil, confirmations: 1, mintedTotal: "470000000"),
            Asset(
                id: "usdc", symbol: "USDC", name: "USD Coin", decimals: 6, model: "account",
                supplyCap: nil, confirmations: 1, mintedTotal: "32000000000"),
        ]

        public static let prices: [Price] = [
            Price(assetId: "btc", quote: "USD", price: money("64215.40"), asOf: nil),
            Price(assetId: "eth", quote: "USD", price: money("3342.18"), asOf: nil),
            Price(assetId: "sol", quote: "USD", price: money("178.92"), asOf: nil),
            Price(assetId: "usdc", quote: "USD", price: money("1.00"), asOf: nil),
        ]

        public static let positions: [Position] = [
            Position(
                assetId: "btc", amount: money("0.48213"), price: money("64215.40"), quote: "USD",
                value: money("30962.09")),
            Position(
                assetId: "eth", amount: money("4.2050"), price: money("3342.18"), quote: "USD",
                value: money("14053.87")),
            Position(
                assetId: "sol", amount: money("36.70"), price: money("178.92"), quote: "USD",
                value: money("6566.36")),
            Position(
                assetId: "usdc", amount: money("2480.00"), price: money("1.00"), quote: "USD",
                value: money("2480.00")),
        ]

        public static let balances: [Balance] = positions.map {
            Balance(
                accountId: "acct-\($0.assetId)", assetId: $0.assetId, amount: $0.amount,
                sequence: 1, userId: user.id)
        }

        public static let transfers: [Transfer] = [
            transfer("t1", "btc", "-0.01200", "transfer", minutesAgo: 4),
            transfer("t2", "eth", "1.5000", "transfer", minutesAgo: 52),
            transfer("t3", "sol", "12.400", "mint", minutesAgo: 180),
            transfer("t4", "usdc", "-500.00", "transfer", minutesAgo: 1500),
            transfer("t5", "btc", "0.05000", "transfer", minutesAgo: 2880),
        ]

        private static func transfer(
            _ id: String, _ assetId: String, _ amount: String, _ kind: String, minutesAgo: Int
        ) -> Transfer {
            Transfer(
                id: id,
                userId: user.id,
                assetId: assetId,
                amount: money(amount),
                kind: kind,
                sequence: 1,
                createdAt: iso(minutesAgo: minutesAgo),
                fromAccountId: nil,
                toAccountId: nil,
                idempotencyKey: nil
            )
        }

        private static func money(_ value: String) -> Money { Money(string: value) ?? .zero }

        private static func iso(minutesAgo: Int) -> String {
            let date = Date().addingTimeInterval(-Double(minutesAgo) * 60)
            return date.ISO8601Format()
        }
    }
#endif
