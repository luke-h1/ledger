import SwiftUI

enum Theme {
    // Backdrop and surfaces
    static let background = Color(red: 0.039, green: 0.043, blue: 0.063)
    static let backgroundRaised = Color(red: 0.067, green: 0.075, blue: 0.102)
    static let surface = Color(red: 0.094, green: 0.102, blue: 0.133)
    static let surfaceRaised = Color(red: 0.125, green: 0.137, blue: 0.176)
    static let hairline = Color.white.opacity(0.08)

    // Brand accents
    static let accent = Color(red: 0.431, green: 0.361, blue: 0.969)
    static let accentBright = Color(red: 0.545, green: 0.478, blue: 1.0)
    static let accentBlue = Color(red: 0.345, green: 0.541, blue: 0.941)

    static let positive = Color(red: 0.204, green: 0.827, blue: 0.600)
    static let negative = Color(red: 0.984, green: 0.443, blue: 0.522)

    // Text
    static let textPrimary = Color.white.opacity(0.96)
    static let textSecondary = Color.white.opacity(0.56)
    static let textTertiary = Color.white.opacity(0.34)

    // Radii
    static let radiusSmall: CGFloat = 12
    static let radiusMedium: CGFloat = 20
    static let radiusLarge: CGFloat = 28
    static let radiusCard: CGFloat = 24

    static var brandGradient: LinearGradient {
        LinearGradient(
            colors: [accentBright, accent, accentBlue],
            startPoint: .topLeading,
            endPoint: .bottomTrailing
        )
    }

    static func changeColor(for isNegative: Bool) -> Color {
        isNegative ? negative : positive
    }

    static var heroWash: RadialGradient {
        RadialGradient(
            colors: [accent.opacity(0.45), accentBlue.opacity(0.12), .clear],
            center: .topLeading,
            startRadius: 0,
            endRadius: 420
        )
    }
}
