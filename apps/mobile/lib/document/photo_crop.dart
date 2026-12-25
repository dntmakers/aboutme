import 'dart:math' as math;

import 'json.dart';

const double minCropZoom = 1;
const double maxCropZoom = 4;

double _round(double value) => (value * 1000000).round() / 1000000;

class PhotoCrop {
  const PhotoCrop({
    required this.x,
    required this.y,
    required this.width,
    required this.height,
  });

  factory PhotoCrop.fromJson(Json value) => PhotoCrop(
    x: (value['x']! as num).toDouble(),
    y: (value['y']! as num).toDouble(),
    width: (value['width']! as num).toDouble(),
    height: (value['height']! as num).toDouble(),
  );

  factory PhotoCrop.square(
    double imageWidth,
    double imageHeight,
    double zoom,
    double centreX,
    double centreY,
  ) {
    final side =
        math.min(imageWidth, imageHeight) /
        zoom.clamp(minCropZoom, maxCropZoom);
    final width = side / imageWidth;
    final height = side / imageHeight;
    return PhotoCrop(
      x: _round((centreX - width / 2).clamp(0, 1 - width)),
      y: _round((centreY - height / 2).clamp(0, 1 - height)),
      width: _round(width),
      height: _round(height),
    );
  }

  factory PhotoCrop.initial(double imageWidth, double imageHeight) =>
      PhotoCrop.square(
        imageWidth,
        imageHeight,
        minCropZoom,
        0.5,
        imageHeight > imageWidth ? 1 / 3 : 0.5,
      );

  final double x;
  final double y;
  final double width;
  final double height;

  double zoom(double imageWidth, double imageHeight) {
    final side = width * imageWidth;
    if (side <= 0) return minCropZoom;
    return (math.min(imageWidth, imageHeight) / side).clamp(
      minCropZoom,
      maxCropZoom,
    );
  }

  PhotoCrop withZoom(double imageWidth, double imageHeight, double zoom) =>
      PhotoCrop.square(
        imageWidth,
        imageHeight,
        zoom,
        x + width / 2,
        y + height / 2,
      );

  PhotoCrop movedBy(double dx, double dy) => PhotoCrop(
    x: _round((x + dx).clamp(0, math.max(0, 1 - width))),
    y: _round((y + dy).clamp(0, math.max(0, 1 - height))),
    width: width,
    height: height,
  );

  Json toJson() => {'x': x, 'y': y, 'width': width, 'height': height};

  @override
  bool operator ==(Object other) =>
      other is PhotoCrop &&
      other.x == x &&
      other.y == y &&
      other.width == width &&
      other.height == height;

  @override
  int get hashCode => Object.hash(x, y, width, height);
}
