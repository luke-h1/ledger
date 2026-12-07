import LedgerKit
import SwiftUI

struct ReceiveView: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var copied = false

    private var address: String { model.session.user?.id ?? "" }

    var body: some View {
        NavigationStack {
            VStack(spacing: 28) {
                Spacer(minLength: 0)

                VStack(spacing: 16) {
                    QRCodeView(string: address)
                        .frame(width: 210, height: 210)
                        .padding(18)
                        .background(.white, in: .rect(cornerRadius: Theme.radiusCard))

                    VStack(spacing: 4) {
                        Text(model.session.user?.displayName ?? "Your account")
                            .font(.headline)
                            .foregroundStyle(Theme.textPrimary)
                        Text(address)
                            .font(.footnote.monospaced())
                            .foregroundStyle(Theme.textSecondary)
                            .lineLimit(1)
                            .truncationMode(.middle)
                            .frame(maxWidth: 240)
                    }
                }

                Text("Share this ID to receive funds on any supported asset.")
                    .font(.footnote)
                    .foregroundStyle(Theme.textTertiary)
                    .multilineTextAlignment(.center)

                Spacer(minLength: 0)

                GlassEffectContainer(spacing: 12) {
                    HStack(spacing: 12) {
                        SecondaryButton(
                            title: copied ? "Copied" : "Copy",
                            systemImage: copied ? "checkmark" : "doc.on.doc"
                        ) {
                            UIPasteboard.general.string = address
                            withAnimation(Motion.snappy) { copied = true }
                            Task {
                                try? await Task.sleep(for: .seconds(1.6))
                                withAnimation(Motion.snappy) { copied = false }
                            }
                        }
                        .sensoryFeedback(.success, trigger: copied)

                        ShareLink(item: address) {
                            Label("Share", systemImage: "square.and.arrow.up")
                                .font(.headline.weight(.semibold))
                                .frame(maxWidth: .infinity)
                                .frame(height: 54)
                        }
                        .buttonStyle(.glassProminent)
                        .buttonBorderShape(.roundedRectangle(radius: Theme.radiusMedium))
                        .tint(Theme.accent)
                    }
                }
            }
            .padding(24)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(AuroraBackground())
            .navigationTitle("Receive")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("Done", systemImage: "xmark") { dismiss() }
                }
            }
        }
        .tint(Theme.accent)
        .presentationDragIndicator(.visible)
    }
}
