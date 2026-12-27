import 'package:material_ui/material_ui.dart';

import 'colors.dart';

const String interfaceFont = 'Plus Jakarta Sans';
const String sealFont = 'Be Vietnam Pro';
const double fieldRadius = 10;
const double dialogRadius = 14;
const double sheetRadius = 22;

TextStyle _style(
  double size,
  double height,
  int weight, {
  double tracking = 0,
}) => TextStyle(
  fontFamily: interfaceFont,
  fontFamilyFallback: const [sealFont],
  fontSize: size,
  height: height,
  letterSpacing: tracking,
  fontWeight: FontWeight(weight),
  fontVariations: [FontVariation('wght', weight.toDouble())],
  leadingDistribution: TextLeadingDistribution.even,
);

int _heavier(int weight, {required bool bold}) =>
    !bold ? weight : (weight >= 700 ? 800 : 700);

TextTheme _textTheme({required bool bold}) {
  TextStyle style(
    double size,
    double height,
    int weight, {
    double tracking = 0,
  }) => _style(size, height, _heavier(weight, bold: bold), tracking: tracking);
  final display = style(32, 1.3, 800, tracking: -0.64);
  final headline = style(24, 1.35, 800, tracking: -0.24);
  final button = style(14, 1.5, 700);
  return TextTheme(
    displayLarge: display,
    displayMedium: display,
    displaySmall: display,
    headlineLarge: headline,
    headlineMedium: headline,
    headlineSmall: headline,
    titleLarge: style(20, 1.4, 700),
    titleMedium: style(16, 1.5, 700),
    titleSmall: button,
    labelLarge: button,
    bodyLarge: style(16, 1.5, 500),
    bodyMedium: style(14, 1.5, 500),
    labelMedium: style(14, 1.5, 600),
    bodySmall: style(12, 1.5, 500),
    labelSmall: style(12, 1.5, 600),
  );
}

ThemeData aboutmeTheme(Brightness brightness, {bool bold = false}) {
  final isLight = brightness == Brightness.light;
  final scheme = isLight ? lightScheme : darkScheme;
  final brand = isLight ? AboutmeColors.light : AboutmeColors.dark;
  final text = _textTheme(bold: bold)
      .apply(bodyColor: scheme.onSurface, displayColor: scheme.onSurface);
  const field = BorderRadius.all(Radius.circular(fieldRadius));
  OutlineInputBorder edge(Color color, double width) => OutlineInputBorder(
    borderRadius: field,
    borderSide: BorderSide(color: color, width: width),
  );
  return ThemeData(
    useMaterial3: true,
    brightness: brightness,
    colorScheme: scheme,
    textTheme: text,
    scaffoldBackgroundColor: scheme.surface,
    splashFactory: NoSplash.splashFactory,
    highlightColor: brand.pressed,
    splashColor: brand.pressed,
    hoverColor: brand.pressed,
    materialTapTargetSize: MaterialTapTargetSize.padded,
    visualDensity: VisualDensity.standard,
    extensions: [brand],
    dividerTheme: DividerThemeData(
      color: scheme.outlineVariant,
      thickness: 1,
      space: 1,
    ),
    iconTheme: IconThemeData(color: scheme.onSurfaceVariant, size: 24),
    appBarTheme: AppBarThemeData(
      toolbarHeight: 56,
      backgroundColor: scheme.surface,
      foregroundColor: scheme.onSurface,
      surfaceTintColor: scheme.surfaceTint,
      elevation: 0,
      scrolledUnderElevation: 0,
      titleTextStyle: text.titleMedium,
    ),
    inputDecorationTheme: InputDecorationThemeData(
      filled: true,
      fillColor: scheme.surface,
      contentPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 12),
      constraints: const BoxConstraints(minHeight: 48),
      hintStyle: text.bodyLarge?.copyWith(color: scheme.onSurfaceVariant),
      errorMaxLines: 4,
      helperMaxLines: 4,
      border: edge(scheme.outline, 1),
      enabledBorder: edge(scheme.outline, 1),
      disabledBorder: edge(scheme.outlineVariant, 1),
      focusedBorder: edge(brand.ring, 2),
      errorBorder: edge(scheme.error, 2),
      focusedErrorBorder: edge(scheme.error, 2),
    ),
    snackBarTheme: SnackBarThemeData(
      behavior: SnackBarBehavior.floating,
      backgroundColor: scheme.inverseSurface,
      contentTextStyle: text.bodyMedium?.copyWith(
        color: scheme.onInverseSurface,
      ),
      actionTextColor: scheme.inversePrimary,
      shape: const RoundedRectangleBorder(borderRadius: field),
      elevation: 0,
    ),
    bottomSheetTheme: BottomSheetThemeData(
      backgroundColor: scheme.surfaceContainerLow,
      surfaceTintColor: scheme.surfaceTint,
      modalBarrierColor: brand.overlay,
      elevation: 0,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(sheetRadius)),
      ),
    ),
    switchTheme: SwitchThemeData(
      thumbColor: const WidgetStatePropertyAll(Color(0xFFFFFFFF)),
      trackColor: WidgetStateProperty.resolveWith(
        (states) => states.contains(WidgetState.selected)
            ? scheme.primary
            : scheme.outline,
      ),
      trackOutlineColor: const WidgetStatePropertyAll(Color(0x00000000)),
    ),
    textSelectionTheme: TextSelectionThemeData(
      cursorColor: scheme.primary,
      selectionColor: scheme.primary.withValues(alpha: 0.24),
      selectionHandleColor: scheme.primary,
    ),
    progressIndicatorTheme: ProgressIndicatorThemeData(
      color: scheme.primary,
      linearTrackColor: scheme.secondaryContainer,
    ),
  );
}
