import LedgerKit
import SwiftUI

struct SendView: View {
    var preselectedAssetId: String?

    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss

    @State private var path: [Step] = []
    @State private var assetId = ""
    @State private var amountText = ""
    @State private var recipient = ""
    @State private var isSubmitting = false
    @State private var errorMessage: String?
    @State private var idempotencyKey = UUID()

    private enum Step: Hashable { case confirm, success }

    private var amount: Money { Money(string: amountText) ?? .zero }

    var body: some View {
        NavigationStack(path: $path) {
            SendAmountView(assetId: $assetId, amountText: $amountText) {
                errorMessage = nil
                idempotencyKey = UUID()
                path.append(.confirm)
            }
            .navigationTitle("Send")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { cancelButton }
            .navigationDestination(for: Step.self, destination: destination)
        }
        .tint(Theme.accent)
        .presentationDragIndicator(.visible)
        .onAppear {
            if assetId.isEmpty {
                assetId =
                    preselectedAssetId
                    ?? model.portfolio.positions.first?.assetId
                    ?? model.market.assets.first?.id
                    ?? ""
            }
        }
    }

    @ViewBuilder
    private func destination(_ step: Step) -> some View {
        switch step {
        case .confirm:
            SendConfirmView(
                assetId: assetId,
                amount: amount,
                recipient: $recipient,
                isSubmitting: isSubmitting,
                errorMessage: errorMessage,
                onSend: submit
            )
            .toolbar { cancelButton }
        case .success:
            SendSuccessView(amount: amount, symbol: model.market.symbol(assetId)) {
                dismiss()
            }
        }
    }

    @ToolbarContentBuilder
    private var cancelButton: some ToolbarContent {
        ToolbarItem(placement: .topBarTrailing) {
            Button("Cancel", systemImage: "xmark") { dismiss() }
        }
    }

    private func submit() {
        Task {
            isSubmitting = true
            errorMessage = nil
            defer { isSubmitting = false }
            do {
                _ = try await model.client.api.createTransfer(
                    assetId: assetId,
                    amount: amount,
                    toUserId: recipient.trimmingCharacters(in: .whitespaces),
                    idempotencyKey: idempotencyKey
                )
                path.append(.success)
                await model.portfolio.load(showSpinner: false)
                await model.activity.loadFirst(showSpinner: false)
            } catch let error as APIError {
                errorMessage = error.message
            } catch {
                errorMessage = "Could not send. Please try again."
            }
        }
    }
}
