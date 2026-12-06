import SwiftUI

struct BrandButton: View {
    let title: String
    var systemImage: String?
    var isLoading: Bool = false
    var isEnabled: Bool = true
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            ZStack {
                if isLoading {
                    ProgressView().tint(.white)
                } else {
                    Label {
                        Text(title)
                    } icon: {
                        if let systemImage { Image(systemName: systemImage) }
                    }
                    .labelStyle(.titleAndIcon)
                    .font(.headline.weight(.semibold))
                }
            }
            .foregroundStyle(.white)
            .frame(maxWidth: .infinity)
            .frame(height: 56)
            .background {
                RoundedRectangle(cornerRadius: Theme.radiusMedium, style: .continuous)
                    .fill(Theme.brandGradient)
                    .opacity(isEnabled ? 1 : 0.4)
            }
            .overlay {
                RoundedRectangle(cornerRadius: Theme.radiusMedium, style: .continuous)
                    .strokeBorder(.white.opacity(0.18), lineWidth: 1)
            }
            .shadow(color: Theme.accent.opacity(isEnabled ? 0.45 : 0), radius: 16, x: 0, y: 10)
        }
        .buttonStyle(.pressable)
        .disabled(!isEnabled || isLoading)
        .animation(Motion.snappy, value: isEnabled)
        .animation(Motion.snappy, value: isLoading)
    }
}

struct SecondaryButton: View {
    let title: String
    var systemImage: String?
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Label {
                Text(title)
            } icon: {
                if let systemImage { Image(systemName: systemImage) }
            }
            .font(.headline.weight(.semibold))
            .foregroundStyle(Theme.textPrimary)
            .frame(maxWidth: .infinity)
            .frame(height: 56)
            .background {
                RoundedRectangle(cornerRadius: Theme.radiusMedium, style: .continuous)
                    .fill(Theme.surfaceRaised)
            }
            .overlay {
                RoundedRectangle(cornerRadius: Theme.radiusMedium, style: .continuous)
                    .strokeBorder(Theme.hairline, lineWidth: 1)
            }
        }
        .buttonStyle(.pressable)
    }
}
