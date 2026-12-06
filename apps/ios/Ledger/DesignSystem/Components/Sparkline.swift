import SwiftUI

struct Sparkline: View {
    let values: [Double]
    var lineColor: Color = Theme.positive
    var lineWidth: CGFloat = 2

    var body: some View {
        GeometryReader { geo in
            let points = normalizedPoints(in: geo.size)
            ZStack {
                if points.count > 1 {
                    linePath(points)
                        .fill(
                            LinearGradient(
                                colors: [lineColor.opacity(0.25), .clear],
                                startPoint: .top, endPoint: .bottom
                            ))
                    linePath(points, closed: false)
                        .stroke(
                            lineColor,
                            style: StrokeStyle(
                                lineWidth: lineWidth, lineCap: .round, lineJoin: .round))
                }
            }
        }
    }

    private func normalizedPoints(in size: CGSize) -> [CGPoint] {
        guard let min = values.min(), let max = values.max(), values.count > 1 else { return [] }
        let range = max - min
        let stepX = size.width / CGFloat(values.count - 1)
        return values.enumerated().map { index, value in
            let ratio = range == 0 ? 0.5 : (value - min) / range
            return CGPoint(x: CGFloat(index) * stepX, y: size.height * (1 - CGFloat(ratio)))
        }
    }

    private func linePath(_ points: [CGPoint], closed: Bool = true) -> Path {
        Path { path in
            guard let first = points.first else { return }
            path.move(to: first)
            for point in points.dropFirst() {
                path.addLine(to: point)
            }
            if closed, let last = points.last {
                path.addLine(to: CGPoint(x: last.x, y: path.boundingRect.maxY))
                path.addLine(to: CGPoint(x: first.x, y: path.boundingRect.maxY))
                path.closeSubpath()
            }
        }
    }
}
