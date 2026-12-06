import SwiftUI

enum Motion {
    static let snappy = Animation.snappy(duration: 0.32, extraBounce: 0.02)
    static let bouncy = Animation.bouncy(duration: 0.5, extraBounce: 0.18)
    static let smooth = Animation.smooth(duration: 0.45)
    static let ticker = Animation.smooth(duration: 0.6)
    static let celebrate = Animation.spring(response: 0.55, dampingFraction: 0.62)
}
