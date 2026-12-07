import LedgerKit
import SwiftUI

struct WalletView: View {
    @Environment(AppModel.self) private var model
    @State private var activeSheet: WalletSheet?
    @State private var path: [String] = []
    @State private var isFunding = false

    private enum WalletSheet: String, Identifiable {
        case send, receive
        var id: String { rawValue }
    }

    private var portfolio: PortfolioStore { model.portfolio }

    private var totalSeries: [Double] {
        model.market.syntheticSeries(
            id: "portfolio", current: portfolio.totalValue.amount, range: .day
        )
        .map { NSDecimalNumber(decimal: $0.price).doubleValue }
    }

    var body: some View {
        NavigationStack(path: $path) {
            ScrollView {
                VStack(alignment: .leading, spacing: 28) {
                    PortfolioHeroView(
                        total: portfolio.totalValue,
                        quote: portfolio.quote,
                        series: totalSeries
                    )
                    actionRow
                    if portfolio.positions.isEmpty, portfolio.hasLoaded {
                        EmptyWalletView(isFunding: isFunding) { await fund() }
                    } else {
                        positionsList
                    }
                }
                .padding(.horizontal, 20)
                .padding(.top, 12)
                .padding(.bottom, 40)
            }
            .scrollIndicators(.hidden)
            .background(AuroraBackground())
            .toolbar { toolbar }
            .toolbarBackground(.hidden, for: .navigationBar)
            .refreshable { await model.portfolio.load(showSpinner: false) }
            .navigationDestination(for: String.self) { assetId in
                AssetDetailView(assetId: assetId)
            }
            .sheet(item: $activeSheet) { sheet in
                switch sheet {
                case .send: SendView()
                case .receive: ReceiveView()
                }
            }
        }
        .tint(Theme.accent)
        .onAppear(perform: applyDebugRoute)
    }

    @ToolbarContentBuilder
    private var toolbar: some ToolbarContent {
        ToolbarItem(placement: .topBarLeading) {
            HStack(spacing: 10) {
                AssetAvatar(
                    symbol: String((model.session.user?.displayName ?? "L").prefix(1)), size: 30)
                Text(model.session.user?.displayName ?? "Wallet")
                    .font(.headline)
                    .foregroundStyle(Theme.textPrimary)
            }
        }
        ToolbarItem(placement: .topBarTrailing) {
            ConnectionDot(state: model.connection)
        }
    }

    private func applyDebugRoute() {
        #if DEBUG
            let args = ProcessInfo.processInfo.arguments
            if let index = args.firstIndex(of: "--open-asset"), index + 1 < args.count, path.isEmpty
            {
                path = [args[index + 1]]
            } else if args.contains("--open-send"), activeSheet == nil {
                activeSheet = .send
            } else if args.contains("--open-receive"), activeSheet == nil {
                activeSheet = .receive
            }
        #endif
    }

    private var actionRow: some View {
        GlassEffectContainer(spacing: 12) {
            HStack(spacing: 12) {
                CircleActionButton(title: "Send", systemImage: "arrow.up", isProminent: true) {
                    activeSheet = .send
                }
                CircleActionButton(title: "Receive", systemImage: "arrow.down") {
                    activeSheet = .receive
                }
                CircleActionButton(title: "Fund", systemImage: "drop.fill") {
                    Task { await fund() }
                }
            }
        }
    }

    private var positionsList: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Assets")
                .font(.title3.weight(.bold))
                .foregroundStyle(Theme.textPrimary)

            if portfolio.isLoading, portfolio.positions.isEmpty {
                ForEach(0..<4, id: \.self) { _ in SkeletonRow() }
            } else {
                ForEach(portfolio.positions) { position in
                    NavigationLink(value: position.assetId) {
                        PortfolioRow(position: position)
                    }
                    .buttonStyle(.pressable(scale: 0.98))
                }
            }
        }
    }

    private func fund() async {
        guard let asset = model.market.assets.first, let amount = Money(string: "1000") else {
            return
        }
        isFunding = true
        defer { isFunding = false }
        try? await model.client.api.faucet(assetId: asset.id, amount: amount)
        await model.portfolio.load(showSpinner: false)
    }
}

struct SkeletonRow: View {
    @State private var shimmer = false

    var body: some View {
        HStack(spacing: 14) {
            Circle().fill(Theme.surfaceRaised).frame(width: 44, height: 44)
            VStack(alignment: .leading, spacing: 6) {
                Capsule().fill(Theme.surfaceRaised).frame(width: 120, height: 12)
                Capsule().fill(Theme.surfaceRaised).frame(width: 80, height: 10)
            }
            Spacer()
            Capsule().fill(Theme.surfaceRaised).frame(width: 60, height: 12)
        }
        .padding(.vertical, 12)
        .opacity(shimmer ? 0.5 : 1)
        .onAppear {
            withAnimation(.easeInOut(duration: 0.9).repeatForever(autoreverses: true)) {
                shimmer = true
            }
        }
    }
}
