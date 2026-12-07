#if DEBUG
    import Foundation

    @MainActor
    struct AppRootNode: IntrospectionNode {
        let model: AppModel
        let console: ReflexConsole

        let name = "app"

        func state() -> [String: Any] {
            ["signedIn": model.session.user != nil, "connection": console.model.connection.label]
        }

        var actions: [IntrospectionAction] { [] }

        var child: IntrospectionNode? {
            model.session.user == nil
                ? AuthNode(model: model, console: console)
                : ShellNode(model: model, console: console)
        }
    }

    @MainActor
    struct AuthNode: IntrospectionNode {
        let model: AppModel
        let console: ReflexConsole

        let name = "auth"

        func state() -> [String: Any] {
            [
                "mode": console.authMode,
                "isSubmitting": model.session.isSubmitting,
                "error": model.session.errorMessage ?? "",
            ]
        }

        var actions: [IntrospectionAction] {
            [
                IntrospectionAction("set-mode", params: ["mode"]) { args in
                    guard let mode = args["mode"] as? String, ["login", "signup"].contains(mode)
                    else { return "mode must be login or signup" }
                    console.authMode = mode
                    return nil
                },
                IntrospectionAction("login", params: ["email", "password"]) { args in
                    if let error = validateCredentials(args) {
                        model.session.errorMessage = error
                        return error
                    }
                    model.session.errorMessage = nil
                    model.seedDemo()
                    return nil
                },
                IntrospectionAction("signup", params: ["email", "password", "displayName"]) {
                    args in
                    if let error = validateCredentials(args) {
                        model.session.errorMessage = error
                        return error
                    }
                    model.session.errorMessage = nil
                    model.seedDemo()
                    return nil
                },
            ]
        }

        var child: IntrospectionNode? { nil }
    }

    private func validateCredentials(_ args: [String: Any]) -> String? {
        guard (args["email"] as? String)?.contains("@") == true else {
            return "A valid email is required."
        }
        guard (args["password"] as? String)?.count ?? 0 >= 8 else {
            return "Password must be at least 8 characters."
        }
        return nil
    }

    @MainActor
    struct ShellNode: IntrospectionNode {
        let model: AppModel
        let console: ReflexConsole

        let name = "shell"

        func state() -> [String: Any] {
            ["tab": console.tab]
        }

        var actions: [IntrospectionAction] {
            [
                IntrospectionAction("select-tab", params: ["tab"]) { args in
                    guard let tab = args["tab"] as? String,
                        ["wallet", "activity", "settings"].contains(tab)
                    else {
                        return "tab must be wallet, activity or settings"
                    }
                    console.tab = tab
                    console.selectedAsset = nil
                    return nil
                },
                IntrospectionAction("logout") { _ in
                    model.session.seedSignedOut()
                    model.handleSignOut()
                    console.tab = "wallet"
                    console.selectedAsset = nil
                    return nil
                },
            ]
        }

        var child: IntrospectionNode? {
            switch console.tab {
            case "wallet": return WalletNode(model: model, console: console)
            case "activity": return ActivityNode(model: model)
            default: return SettingsNode(model: model)
            }
        }
    }

    @MainActor
    struct WalletNode: IntrospectionNode {
        let model: AppModel
        let console: ReflexConsole

        let name = "wallet"

        func state() -> [String: Any] {
            [
                "total": model.portfolio.totalValue.description,
                "quote": model.portfolio.quote,
                "connection": model.connection.label,
                "positions": model.portfolio.positions.map {
                    [
                        "symbol": model.market.symbol($0.assetId), "amount": $0.amount.description,
                        "value": $0.value.description,
                    ]
                },
            ]
        }

        var actions: [IntrospectionAction] {
            [
                IntrospectionAction("open-asset", params: ["assetId"]) { args in
                    guard let assetId = args["assetId"] as? String,
                        model.portfolio.position(for: assetId) != nil
                    else {
                        return "no holding for that asset"
                    }
                    console.selectedAsset = assetId
                    return nil
                },
                IntrospectionAction("send", params: ["assetId", "amount", "to"]) { args in
                    sendFixture(args)
                },
            ]
        }

        var child: IntrospectionNode? {
            guard let assetId = console.selectedAsset else { return nil }
            return AssetNode(model: model, console: console, assetId: assetId)
        }

        private func sendFixture(_ args: [String: Any]) -> String? {
            guard let assetId = args["assetId"] as? String else { return "assetId required" }
            guard let amount = amountArg(args["amount"]) else { return "amount required" }
            guard let to = args["to"] as? String, to.count >= 8 else {
                return "recipient (to) required"
            }
            var positions = model.portfolio.positions
            guard let index = positions.firstIndex(where: { $0.assetId == assetId }) else {
                return "no holding for that asset"
            }
            let current = positions[index]
            if amount > current.amount { return "insufficient balance" }
            let price = model.market.price(assetId)?.price.amount ?? 0
            let newAmount = current.amount - amount
            positions[index] = Position(
                assetId: assetId, amount: newAmount, price: current.price, quote: current.quote,
                value: Money(newAmount.amount * price))
            let balances = positions.map {
                Balance(
                    accountId: "acct-\($0.assetId)", assetId: $0.assetId, amount: $0.amount,
                    sequence: 1, userId: model.session.user?.id)
            }
            model.portfolio.seed(positions: positions, balances: balances)

            var transfers = model.activity.transfers
            transfers.insert(
                Transfer(
                    id: UUID().uuidString, userId: model.session.user?.id, assetId: assetId,
                    amount: Money(amount.amount * -1),
                    kind: "transfer", sequence: Int64(transfers.count + 1),
                    createdAt: Date().ISO8601Format(),
                    fromAccountId: nil, toAccountId: to, idempotencyKey: UUID().uuidString),
                at: 0
            )
            model.activity.seed(transfers)
            return nil
        }

        private func amountArg(_ value: Any?) -> Money? {
            if let string = value as? String { return Money(string: string) }
            if let number = value as? NSNumber { return Money(string: number.stringValue) }
            return nil
        }
    }

    @MainActor
    struct AssetNode: IntrospectionNode {
        let model: AppModel
        let console: ReflexConsole
        let assetId: String

        let name = "asset-detail"

        func state() -> [String: Any] {
            let position = model.portfolio.position(for: assetId)
            return [
                "symbol": model.market.symbol(assetId),
                "price": model.market.price(assetId)?.price.description ?? "0",
                "balance": model.portfolio.balance(for: assetId).description,
                "value": position?.value.description ?? "0",
                "range": console.assetRange,
            ]
        }

        var actions: [IntrospectionAction] {
            [
                IntrospectionAction("set-range", params: ["range"]) { args in
                    guard let range = args["range"] as? String, PriceRange(rawValue: range) != nil
                    else {
                        return
                            "range must be one of \(PriceRange.allCases.map(\.rawValue).joined(separator: ", "))"
                    }
                    console.assetRange = range
                    return nil
                },
                IntrospectionAction("back") { _ in
                    console.selectedAsset = nil
                    return nil
                },
            ]
        }

        var child: IntrospectionNode? { nil }
    }

    @MainActor
    struct ActivityNode: IntrospectionNode {
        let model: AppModel
        let name = "activity"

        func state() -> [String: Any] {
            [
                "count": model.activity.transfers.count,
                "transfers": model.activity.transfers.prefix(20).map {
                    [
                        "asset": model.market.symbol($0.assetId), "amount": $0.amount.description,
                        "kind": $0.kind ?? "transfer",
                    ]
                },
            ]
        }

        var actions: [IntrospectionAction] { [] }
        var child: IntrospectionNode? { nil }
    }

    @MainActor
    struct SettingsNode: IntrospectionNode {
        let model: AppModel
        let name = "settings"

        func state() -> [String: Any] {
            [
                "displayName": model.session.user?.displayName ?? "",
                "email": model.session.user?.email ?? "",
                "connection": model.connection.label,
            ]
        }

        var actions: [IntrospectionAction] { [] }
        var child: IntrospectionNode? { nil }
    }

    extension ConnectionState {
        fileprivate var label: String {
            switch self {
            case .connected: return "connected"
            case .connecting: return "connecting"
            case .disconnected: return "disconnected"
            }
        }
    }
#endif
