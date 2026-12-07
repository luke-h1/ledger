import LedgerKit
import SwiftUI

struct SendConfirmView: View {
    let assetId: String
    let amount: Money
    @Binding var recipient: String
    let isSubmitting: Bool
    let errorMessage: String?
    let onSend: () -> Void

    @Environment(AppModel.self) private var model

    private var symbol: String { model.market.symbol(assetId) }
    private var quote: String { model.market.price(assetId)?.quote ?? model.portfolio.quote }
    private var price: Decimal { model.market.price(assetId)?.price.amount ?? 0 }
    private var canSend: Bool { recipient.trimmingCharacters(in: .whitespaces).count >= 8 }

    var body: some View {
        ScrollView {
            VStack(spacing: 16) {
                summary
                LedgerTextField(
                    title: "Recipient ID", systemImage: "person.crop.circle", text: $recipient)

                if let errorMessage {
                    Text(errorMessage)
                        .font(.footnote.weight(.medium))
                        .foregroundStyle(Theme.negative)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .transition(.opacity)
                }
            }
            .padding(20)
        }
        .scrollDismissesKeyboard(.interactively)
        .background(AuroraBackground())
        .navigationTitle("Confirm")
        .navigationBarTitleDisplayMode(.inline)
        .safeAreaInset(edge: .bottom) {
            PrimaryButton(
                title: "Send \(symbol)", systemImage: "paperplane.fill",
                isLoading: isSubmitting, isEnabled: canSend, action: onSend
            )
            .padding(.horizontal, 20)
            .padding(.vertical, 12)
        }
        .animation(Motion.snappy, value: errorMessage)
    }

    private var summary: some View {
        GlassCard(padding: 22) {
            VStack(spacing: 16) {
                AssetAvatar(symbol: symbol, size: 56)
                VStack(spacing: 4) {
                    Text("\(Formatting.amount(amount, maxFractionDigits: 8)) \(symbol)")
                        .font(.system(size: 34, weight: .bold, design: .rounded))
                        .monospacedDigit()
                        .foregroundStyle(Theme.textPrimary)
                    Text(Formatting.currency(amount.amount * price, code: quote))
                        .font(.subheadline.monospacedDigit())
                        .foregroundStyle(Theme.textSecondary)
                }
                Divider().overlay(Theme.hairline)
                detailRow("From", model.session.user?.displayName ?? "You")
                detailRow("Network fee", "Free")
            }
            .frame(maxWidth: .infinity)
        }
    }

    private func detailRow(_ label: String, _ value: String) -> some View {
        HStack {
            Text(label).foregroundStyle(Theme.textSecondary)
            Spacer()
            Text(value).foregroundStyle(Theme.textPrimary).fontWeight(.medium)
        }
        .font(.subheadline)
    }
}
