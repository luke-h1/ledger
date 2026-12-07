import Charts
import LedgerKit
import SwiftUI

struct PriceChartView: View {
    let points: [PricePoint]
    let isNegative: Bool
    @Binding var selection: PricePoint?

    private var lineColor: Color { Theme.changeColor(for: isNegative) }

    private var yDomain: ClosedRange<Double> {
        let values = points.map(\.doubleValue)
        guard let min = values.min(), let max = values.max(), min < max else {
            return 0...1
        }
        let pad = (max - min) * 0.12
        return (min - pad)...(max + pad)
    }

    var body: some View {
        Chart {
            ForEach(points) { point in
                LineMark(
                    x: .value("Time", point.date),
                    y: .value("Price", point.doubleValue)
                )
                .interpolationMethod(.catmullRom)
                .lineStyle(StrokeStyle(lineWidth: 2.5, lineCap: .round))
                .foregroundStyle(lineGradient)

                AreaMark(
                    x: .value("Time", point.date),
                    yStart: .value("Floor", yDomain.lowerBound),
                    yEnd: .value("Price", point.doubleValue)
                )
                .interpolationMethod(.catmullRom)
                .foregroundStyle(areaGradient)
            }

            if let selection {
                RuleMark(x: .value("Selected", selection.date))
                    .foregroundStyle(Theme.textTertiary.opacity(0.6))
                    .lineStyle(StrokeStyle(lineWidth: 1, dash: [4, 4]))

                PointMark(
                    x: .value("Selected", selection.date),
                    y: .value("Price", selection.doubleValue)
                )
                .symbolSize(140)
                .foregroundStyle(lineColor)
                .annotation(position: .overlay) {
                    Circle().fill(.white).frame(width: 8, height: 8)
                }
            }
        }
        .chartXAxis(.hidden)
        .chartYAxis(.hidden)
        .chartYScale(domain: yDomain)
        .chartPlotStyle { plot in plot.background(.clear) }
        .chartOverlay { proxy in
            GeometryReader { geo in
                Rectangle()
                    .fill(.clear)
                    .contentShape(Rectangle())
                    .gesture(scrubGesture(proxy: proxy, geo: geo))
            }
        }
        .sensoryFeedback(.selection, trigger: selection?.date)
        .frame(height: 220)
    }

    private var lineGradient: LinearGradient {
        LinearGradient(
            colors: [lineColor, lineColor.opacity(0.7)], startPoint: .leading, endPoint: .trailing)
    }

    private var areaGradient: LinearGradient {
        LinearGradient(
            colors: [lineColor.opacity(0.28), .clear], startPoint: .top, endPoint: .bottom)
    }

    private func scrubGesture(proxy: ChartProxy, geo: GeometryProxy) -> some Gesture {
        DragGesture(minimumDistance: 0)
            .onChanged { value in
                guard let plotFrame = proxy.plotFrame else { return }
                let origin = geo[plotFrame].origin
                let x = value.location.x - origin.x
                guard let date: Date = proxy.value(atX: x) else { return }
                selection = nearest(to: date)
            }
            .onEnded { _ in
                selection = nil
            }
    }

    private func nearest(to date: Date) -> PricePoint? {
        points.min { abs($0.date.timeIntervalSince(date)) < abs($1.date.timeIntervalSince(date)) }
    }
}

extension PricePoint {
    var doubleValue: Double { NSDecimalNumber(decimal: price).doubleValue }
}
