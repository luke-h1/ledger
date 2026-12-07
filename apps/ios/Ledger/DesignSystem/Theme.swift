import SwiftUI

enum Theme {
    static let background = Color(red: 0.027, green: 0.027, blue: 0.035)
    static let surface = Color.white.opacity(0.06)
    static let surfaceRaised = Color.white.opacity(0.11)
    static let hairline = Color.white.opacity(0.08)

    static let accent = Color(red: 0.49, green: 0.42, blue: 1.0)
    static let positive = Color(red: 0.20, green: 0.83, blue: 0.56)
    static let negative = Color(red: 0.98, green: 0.42, blue: 0.48)

    static let textPrimary = Color.white
    static let textSecondary = Color.white.opacity(0.58)
    static let textTertiary = Color.white.opacity(0.36)

    static let radiusSmall: CGFloat = 12
    static let radiusMedium: CGFloat = 18
    static let radiusCard: CGFloat = 24

    static let glassTint = Color.white.opacity(0.04)

    static func changeColor(for isNegative: Bool) -> Color {
        isNegative ? negative : positive
    }
}
