import Cocoa

let size = 1024
let rep = NSBitmapImageRep(
  bitmapDataPlanes: nil, pixelsWide: size, pixelsHigh: size, bitsPerSample: 8, samplesPerPixel: 4,
  hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
let rect = NSRect(x: 64, y: 64, width: 896, height: 896)
let bg = NSBezierPath(roundedRect: rect, xRadius: 207, yRadius: 207)
NSGradient(
  starting: NSColor(srgbRed: 0.03, green: 0.13, blue: 0.32, alpha: 1),
  ending: NSColor(srgbRed: 0.13, green: 0.29, blue: 0.73, alpha: 1))!.draw(in: bg, angle: 62)
let mint = NSColor(srgbRed: 0.17, green: 0.95, blue: 0.81, alpha: 1)
mint.setStroke()
let drop = NSBezierPath()
drop.move(to: NSPoint(x: 512, y: 819))
drop.curve(
  to: NSPoint(x: 270, y: 447), controlPoint1: NSPoint(x: 462, y: 748),
  controlPoint2: NSPoint(x: 270, y: 596))
drop.curve(
  to: NSPoint(x: 754, y: 447), controlPoint1: NSPoint(x: 270, y: 128),
  controlPoint2: NSPoint(x: 754, y: 128))
drop.curve(
  to: NSPoint(x: 512, y: 819), controlPoint1: NSPoint(x: 754, y: 596),
  controlPoint2: NSPoint(x: 562, y: 748))
drop.close()
drop.lineJoinStyle = .round
drop.lineWidth = 61
drop.stroke()
NSColor.white.setFill()
NSColor.white.setStroke()
let play = NSBezierPath()
play.move(to: NSPoint(x: 456, y: 575))
play.line(to: NSPoint(x: 456, y: 373))
play.line(to: NSPoint(x: 626, y: 474))
play.close()
play.lineJoinStyle = .round
play.lineWidth = 31
play.fill()
play.stroke()
try rep.representation(using: .png, properties: [:])!.write(
  to: URL(fileURLWithPath: CommandLine.arguments[1]))
