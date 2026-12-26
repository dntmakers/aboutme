import 'dart:math' as math;

import 'package:flutter/rendering.dart';
import 'package:material_ui/material_ui.dart';

const double _leastForm = 160;
const double _leastBody = 120;

bool isTyping(BuildContext context) => View.of(context).viewInsets.bottom > 0;

bool isCramped(BuildContext context, double height) =>
    isTyping(context) &&
    height - MediaQuery.viewInsetsOf(context).bottom < _leastBody;

class PinnedActions extends StatelessWidget {
  const PinnedActions({
    required this.result,
    required this.bottom,
    required this.taken,
    super.key,
  });

  final Widget? result;
  final Widget? bottom;
  final double taken;

  @override
  Widget build(BuildContext context) => _GivingWay(
    isTyping: isTyping(context),
    taken: taken + MediaQuery.viewInsetsOf(context).bottom,
    least: _leastForm * MediaQuery.textScalerOf(context).scale(1),
    keyboard: MediaQuery.viewInsetsOf(context).bottom,
    children: [
      result ?? const SizedBox.shrink(),
      bottom ?? const SizedBox.shrink(),
    ],
  );
}

class _GivingWay extends MultiChildRenderObjectWidget {
  const _GivingWay({
    required this.isTyping,
    required this.taken,
    required this.least,
    required this.keyboard,
    required super.children,
  });

  final bool isTyping;
  final double taken;
  final double least;
  final double keyboard;

  @override
  RenderObject createRenderObject(BuildContext context) =>
      _RenderGivingWay(isTyping, taken, least, keyboard);

  @override
  void updateRenderObject(BuildContext context, _RenderGivingWay render) =>
      render.update(isTyping, taken, least, keyboard);
}

class _Place extends ContainerBoxParentData<RenderBox> {
  bool isShown = true;
}

class _RenderGivingWay extends RenderBox
    with
        ContainerRenderObjectMixin<RenderBox, _Place>,
        RenderBoxContainerDefaultsMixin<RenderBox, _Place> {
  _RenderGivingWay(this._isTyping, this._taken, this._least, this._keyboard);

  bool _isTyping;
  double _taken;
  double _least;
  double _keyboard;

  void update(bool isTyping, double taken, double least, double keyboard) {
    if (isTyping == _isTyping &&
        taken == _taken &&
        least == _least &&
        keyboard == _keyboard) {
      return;
    }
    _isTyping = isTyping;
    _taken = taken;
    _least = least;
    _keyboard = keyboard;
    markNeedsLayout();
  }

  static _Place _placeOf(RenderBox child) => child.parentData! as _Place;

  Iterable<RenderBox> get _shown =>
      getChildrenAsList().where((child) => _placeOf(child).isShown);

  @override
  void setupParentData(RenderBox child) {
    if (child.parentData is! _Place) child.parentData = _Place();
  }

  @override
  void performLayout() {
    final width = constraints.maxWidth;
    final children = getChildrenAsList();
    for (final child in children) {
      child.layout(
        BoxConstraints.tightFor(
          width: width,
        ).copyWith(maxHeight: math.max(0, constraints.maxHeight - _keyboard)),
        parentUsesSize: true,
      );
      _placeOf(child).isShown = true;
    }
    double height() => _shown.fold(0, (sum, child) => sum + child.size.height);
    if (_isTyping) {
      for (final child in children.reversed) {
        if (constraints.maxHeight - _taken - height() >= _least) break;
        _placeOf(child).isShown = false;
      }
    }
    var top = 0.0;
    for (final child in _shown) {
      _placeOf(child).offset = Offset(0, top);
      top += child.size.height;
    }
    size = constraints.constrain(Size(width, top == 0 ? 0 : top + _keyboard));
  }

  @override
  void paint(PaintingContext context, Offset offset) {
    for (final child in _shown) {
      context.paintChild(child, _placeOf(child).offset + offset);
    }
  }

  @override
  bool hitTestChildren(BoxHitTestResult result, {required Offset position}) =>
      _shown.any(
        (child) => result.addWithPaintOffset(
          offset: _placeOf(child).offset,
          position: position,
          hitTest: (result, position) =>
              child.hitTest(result, position: position),
        ),
      );

  @override
  void visitChildrenForSemantics(RenderObjectVisitor visitor) =>
      _shown.forEach(visitor);
}
