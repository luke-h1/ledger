#if DEBUG
    import Testing
    @testable import LedgerKit

    @MainActor
    struct ReflexBehaviorTests {
        private func console(signedOut: Bool = false) -> ReflexConsole {
            let console = ReflexConsole()
            if signedOut { console.bootSignedOut() } else { console.bootFixtures() }
            return console
        }

        @Test func fixturesBootIntoWalletWithValue() {
            let c = console()
            #expect(c.focused().name == "wallet")
            let total = c.focused().state()["total"] as? String ?? "0"
            #expect((Double(total) ?? 0) > 0)
        }

        @Test func signedOutFocusesAuth() {
            let c = console(signedOut: true)
            #expect(c.focused().name == "auth")
        }

        @Test func loginMovesToWallet() async {
            let c = console(signedOut: true)
            _ = await c.run("login", args: ["email": "ada@ledger.dev", "password": "supersecret"])
            #expect(c.focused().name == "wallet")
        }

        @Test func loginRejectsShortPassword() async {
            let c = console(signedOut: true)
            _ = await c.run("login", args: ["email": "ada@ledger.dev", "password": "short"])
            let node = c.focused()
            #expect(node.name == "auth")
            #expect((node.state()["error"] as? String ?? "").contains("8 characters"))
        }

        @Test func openAssetDrillsIn() async {
            let c = console()
            _ = await c.run("open-asset", args: ["assetId": "btc"])
            let node = c.focused()
            #expect(node.name == "asset-detail")
            #expect(node.state()["symbol"] as? String == "BTC")
        }

        @Test func setRangeThenBack() async {
            let c = console()
            _ = await c.run("open-asset", args: ["assetId": "eth"])
            _ = await c.run("set-range", args: ["range": "1W"])
            #expect(c.focused().state()["range"] as? String == "1W")
            _ = await c.run("back")
            #expect(c.focused().name == "wallet")
        }

        @Test func sendReducesBalanceAndLogsTransfer() async {
            let c = console()
            let before = c.model.portfolio.balance(for: "btc")
            let countBefore = c.model.activity.transfers.count

            let result = await c.run(
                "send", args: ["assetId": "btc", "amount": "0.1", "to": "recipient-id-1234"])
            #expect(!result.contains("error"))

            let after = c.model.portfolio.balance(for: "btc")
            #expect(after < before)
            #expect(c.model.activity.transfers.count == countBefore + 1)
        }

        @Test func sendRejectsOverspend() async {
            let c = console()
            let result = await c.run(
                "send", args: ["assetId": "btc", "amount": "9999", "to": "recipient-id-1234"])
            #expect(result.contains("insufficient"))
        }

        @Test func switchTabToSettingsShowsProfile() async {
            let c = console()
            _ = await c.run("select-tab", args: ["tab": "settings"])
            let node = c.focused()
            #expect(node.name == "settings")
            #expect((node.state()["email"] as? String ?? "").contains("@"))
        }

        @Test func logoutReturnsToAuth() async {
            let c = console()
            _ = await c.run("logout")
            #expect(c.focused().name == "auth")
        }
    }
#endif
