import LedgerKit
import SwiftUI

struct AssetDetailView: View {
    let assetId: String
    @Environment(AppModel.self) private var model

    @State private var range: PriceRange = .day
    @State private var selection: PricePoint?
    @State private var activeSheet: DetailSheet?

    private enum DetailSheet: String, Identifiable {
        case send, receive
        var id: String { rawValue }
    }

    private var symbol: String { model.market.symbol(assetId) }
    private var name: String { model.market.asset(assetId)?.name ?? symbol }
    private var quote: String { model.market.price(assetId)?.quote ?? model.portfolio.quote }

    private var points: [PricePoint] {
        model.market.history(for: assetId, range: range)
    }

    private var changeFraction: Double {
        guard let first = points.first?.doubleValue, let last = points.last?.doubleValue, first != 0
        else { return 0 }
        return (last - first) / first
    }

    private var displayedPrice: Decimal {
        selection?.price ?? model.market.price(assetId)?.price.amount ?? 0
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 24) {
                header
                PriceChartView(
                    points: points, isNegative: changeFraction < 0, selection: $selection
                )
                .padding(.horizontal, -20)
                .animation(Motion.smooth, value: range)
                RangeSelector(range: $range)
                holdingsCard
            }
            .padding(.horizontal, 20)
            .padding(.top, 8)
            .padding(.bottom, 24)
        }
        .scrollIndicators(.hidden)
        .background(AuroraBackground())
        .navigationTitle(name)
        .navigationBarTitleDisplayMode(.inline)
        .toolbarBackground(.hidden, for: .navigationBar)
        .safeAreaInset(edge: .bottom) { actions }
        .sheet(item: $activeSheet) { sheet in
            switch sheet {
            case .send: SendView(preselectedAssetId: assetId)
            case .receive: ReceiveView()
            }
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 8) {
                AssetAvatar(symbol: symbol, size: 24)
                Text(symbol)
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(Theme.textSecondary)
            }
            Text(Formatting.currency(displayedPrice, code: quote))
                .font(.system(size: 40, weight: .bold, design: .rounded))
                .monospacedDigit()
                .foregroundStyle(Theme.textPrimary)
                .contentTransition(.numericText())
                .animation(Motion.snappy, value: displayedPrice)

            if let selection {
                Text(selection.date.formatted(date: .abbreviated, time: .shortened))
                    .font(.subheadline)
                    .foregroundStyle(Theme.textSecondary)
                    .transition(.opacity)
            } else {
                changeLabel
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .animation(Motion.snappy, value: selection?.date)
    }

    private var changeLabel: some View {
        HStack(spacing: 6) {
            Image(systemName: changeFraction < 0 ? "arrow.down.right" : "arrow.up.right")
                .font(.caption.weight(.bold))
            Text(Formatting.signedPercent(changeFraction))
                .monospacedDigit()
            Text(range.rawValue)
                .foregroundStyle(Theme.textSecondary)
        }
        .font(.subheadline.weight(.semibold))
        .foregroundStyle(Theme.changeColor(for: changeFraction < 0))
        .contentTransition(.numericText())
        .animation(Motion.ticker, value: changeFraction)
    }

    private var holdingsCard: some View {
        GlassCard {
            HStack {
                VStack(alignment: .leading, spacing: 4) {
                    Text("Your balance")
                        .font(.footnote)
                        .foregroundStyle(Theme.textSecondary)
                    Text(
                        "\(Formatting.amount(model.portfolio.balance(for: assetId), maxFractionDigits: 8)) \(symbol)"
                    )
                    .font(.title3.weight(.semibold).monospacedDigit())
                    .foregroundStyle(Theme.textPrimary)
                    .contentTransition(.numericText())
                }
                Spacer()
                if let position = model.portfolio.position(for: assetId) {
                    VStack(alignment: .trailing, spacing: 4) {
                        Text("Value")
                            .font(.footnote)
                            .foregroundStyle(Theme.textSecondary)
                        Text(Formatting.currency(position.value, code: quote))
                            .font(.title3.weight(.semibold).monospacedDigit())
                            .foregroundStyle(Theme.textPrimary)
                            .contentTransition(.numericText())
                    }
                }
            }
        }
        .animation(Motion.ticker, value: model.portfolio.balance(for: assetId))
    }

    private var actions: some View {
        GlassEffectContainer(spacing: 12) {
            HStack(spacing: 12) {
                PrimaryButton(title: "Send", systemImage: "arrow.up") { activeSheet = .send }
                SecondaryButton(title: "Receive", systemImage: "arrow.down") {
                    activeSheet = .receive
                }
            }
        }
        .padding(.horizontal, 20)
        .padding(.vertical, 12)
    }
}
