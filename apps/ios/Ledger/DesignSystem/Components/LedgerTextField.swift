import SwiftUI

struct LedgerTextField: View {
    let title: String
    let systemImage: String
    @Binding var text: String
    var isSecure = false
    var contentType: UITextContentType?
    var keyboard: UIKeyboardType = .default

    @FocusState private var focused: Bool
    @State private var reveal = false

    var body: some View {
        HStack(spacing: 12) {
            Image(systemName: systemImage)
                .font(.system(size: 16, weight: .semibold))
                .foregroundStyle(focused ? Theme.accent : Theme.textTertiary)
                .frame(width: 22)

            Group {
                if isSecure, !reveal {
                    SecureField(title, text: $text)
                } else {
                    TextField(title, text: $text)
                }
            }
            .focused($focused)
            .textInputAutocapitalization(.never)
            .autocorrectionDisabled()
            .textContentType(contentType)
            .keyboardType(keyboard)
            .font(.body)
            .foregroundStyle(Theme.textPrimary)
            .tint(Theme.accent)

            if isSecure {
                Button {
                    reveal.toggle()
                } label: {
                    Image(systemName: reveal ? "eye.slash.fill" : "eye.fill")
                        .font(.system(size: 15))
                        .foregroundStyle(Theme.textTertiary)
                }
                .buttonStyle(.pressable)
                .accessibilityLabel(reveal ? "Hide password" : "Show password")
            }
        }
        .padding(.horizontal, 16)
        .frame(height: 54)
        .glassEffect(.regular.tint(Theme.glassTint), in: .rect(cornerRadius: Theme.radiusMedium))
        .overlay {
            RoundedRectangle(cornerRadius: Theme.radiusMedium, style: .continuous)
                .strokeBorder(Theme.accent.opacity(focused ? 0.7 : 0), lineWidth: 1)
        }
        .animation(Motion.snappy, value: focused)
    }
}
