import 'package:material_ui/material_ui.dart';

const ColorScheme lightScheme = ColorScheme(
  brightness: Brightness.light,
  primary: Color(0xFF594BAD),
  onPrimary: Color(0xFFFFFFFF),
  primaryContainer: Color(0xFFECE2FF),
  onPrimaryContainer: Color(0xFF1A1650),
  secondary: Color(0xFF1A1650),
  onSecondary: Color(0xFFFFFFFF),
  secondaryContainer: Color(0xFFF1EFFA),
  onSecondaryContainer: Color(0xFF1A1650),
  tertiary: Color(0xFF1A1650),
  onTertiary: Color(0xFFFFFFFF),
  tertiaryContainer: Color(0xFFF1EFFA),
  onTertiaryContainer: Color(0xFF1A1650),
  error: Color(0xFF914D00),
  onError: Color(0xFFFFFFFF),
  errorContainer: Color(0xFFF7F3ED),
  onErrorContainer: Color(0xFF914D00),
  surface: Color(0xFFFFFFFF),
  onSurface: Color(0xFF1A1650),
  surfaceDim: Color(0xFFF1EFFA),
  surfaceBright: Color(0xFFFFFFFF),
  surfaceContainerLowest: Color(0xFFFFFFFF),
  surfaceContainerLow: Color(0xFFFFFFFF),
  surfaceContainer: Color(0xFFFFFFFF),
  surfaceContainerHigh: Color(0xFFFFFFFF),
  surfaceContainerHighest: Color(0xFFF1EFFA),
  onSurfaceVariant: Color(0xFF55517D),
  outline: Color(0xFF7F7AAE),
  outlineVariant: Color(0xFFE3E0F2),
  shadow: Color(0xFF1A1650),
  scrim: Color(0xFF1A1650),
  inverseSurface: Color(0xFF1A1650),
  onInverseSurface: Color(0xFFFFFFFF),
  inversePrimary: Color(0xFFAEA7ED),
  surfaceTint: Color(0x00000000),
);

const ColorScheme darkScheme = ColorScheme(
  brightness: Brightness.dark,
  primary: Color(0xFF7267C0),
  onPrimary: Color(0xFFFFFFFF),
  primaryContainer: Color(0xFF1C172F),
  onPrimaryContainer: Color(0xFFD3CAD0),
  secondary: Color(0xFFD3CAD0),
  onSecondary: Color(0xFF0E0A0D),
  secondaryContainer: Color(0xFF251B23),
  onSecondaryContainer: Color(0xFFD3CAD0),
  tertiary: Color(0xFFD3CAD0),
  onTertiary: Color(0xFF0E0A0D),
  tertiaryContainer: Color(0xFF251B23),
  onTertiaryContainer: Color(0xFFD3CAD0),
  error: Color(0xFFF0AB72),
  onError: Color(0xFF0E0A0D),
  errorContainer: Color(0xFF2C2020),
  onErrorContainer: Color(0xFFF0AB72),
  surface: Color(0xFF0E0A0D),
  onSurface: Color(0xFFD3CAD0),
  surfaceDim: Color(0xFF151015),
  surfaceBright: Color(0xFF0E0A0D),
  surfaceContainerLowest: Color(0xFF0E0A0D),
  surfaceContainerLow: Color(0xFF1B1419),
  surfaceContainer: Color(0xFF1B1419),
  surfaceContainerHigh: Color(0xFF1B1419),
  surfaceContainerHighest: Color(0xFF251B23),
  onSurfaceVariant: Color(0xFFA3959F),
  outline: Color(0xFF7E6D7A),
  outlineVariant: Color(0xFF2E242C),
  shadow: Color(0xFF000000),
  scrim: Color(0xFF040203),
  inverseSurface: Color(0xFFD3CAD0),
  onInverseSurface: Color(0xFF0E0A0D),
  inversePrimary: Color(0xFF4F3DA5),
  surfaceTint: Color(0x00000000),
);

@immutable
class AboutmeColors extends ThemeExtension<AboutmeColors> {
  const AboutmeColors({
    required this.seal,
    required this.sealPressed,
    required this.sealText,
    required this.sealTint,
    required this.primaryPressed,
    required this.brandText,
    required this.link,
    required this.sun,
    required this.hairline,
    required this.ring,
    required this.pressed,
    required this.destructivePressed,
    required this.overlay,
    required this.chartBar,
    required this.logoMark,
    required this.shadowFloat,
    required this.shadowDialog,
    required this.shadowPaper,
  });

  static const AboutmeColors light = AboutmeColors(
    seal: Color(0xFFDE1B5A),
    sealPressed: Color(0xFFC7134D),
    sealText: Color(0xFFC7134D),
    sealTint: Color(0xFFFBEEF3),
    primaryPressed: Color(0xFF4C3C9C),
    brandText: Color(0xFF4F3DA5),
    link: Color(0xFF4336C9),
    sun: Color(0xFFFFF2C2),
    hairline: Color(0x241A1650),
    ring: Color(0xFF1A1650),
    pressed: Color(0x141A1650),
    destructivePressed: Color(0x1A914D00),
    overlay: Color(0x8C1A1650),
    chartBar: Color(0xFF594BAD),
    logoMark: Color(0xFFDE1B5A),
    shadowFloat: [
      BoxShadow(
        offset: Offset(0, 16),
        blurRadius: 24,
        spreadRadius: -14,
        color: Color(0x8C1A1650),
      ),
    ],
    shadowDialog: [
      BoxShadow(
        offset: Offset(0, 32),
        blurRadius: 64,
        spreadRadius: -24,
        color: Color(0x801A1650),
      ),
      BoxShadow(offset: Offset(0, 2), blurRadius: 8, color: Color(0x1F1A1650)),
    ],
    shadowPaper: [
      BoxShadow(offset: Offset(0, 1), blurRadius: 2, color: Color(0x0F171A18)),
      BoxShadow(
        offset: Offset(0, 12),
        blurRadius: 32,
        color: Color(0x1A171A18),
      ),
    ],
  );

  static const AboutmeColors dark = AboutmeColors(
    seal: Color(0xFFC42D58),
    sealPressed: Color(0xFFB42650),
    sealText: Color(0xFFE2788F),
    sealTint: Color(0xFF291B21),
    primaryPressed: Color(0xFF675BB3),
    brandText: Color(0xFFAEA7ED),
    link: Color(0xFFB59BDB),
    sun: Color(0xFF271A07),
    hairline: Color(0x24D3CAD0),
    ring: Color(0xFFCDBCD9),
    pressed: Color(0x14D3CAD0),
    destructivePressed: Color(0x1AF0AB72),
    overlay: Color(0xB8040203),
    chartBar: Color(0xFF8F85D7),
    logoMark: Color(0xFFE2788F),
    shadowFloat: [
      BoxShadow(
        offset: Offset(0, 16),
        blurRadius: 24,
        spreadRadius: -14,
        color: Color(0xB3000000),
      ),
    ],
    shadowDialog: [
      BoxShadow(
        offset: Offset(0, 32),
        blurRadius: 64,
        spreadRadius: -24,
        color: Color(0xCC000000),
      ),
      BoxShadow(offset: Offset(0, 2), blurRadius: 8, color: Color(0x66000000)),
    ],
    shadowPaper: [
      BoxShadow(offset: Offset(0, 1), blurRadius: 2, color: Color(0x66000000)),
      BoxShadow(
        offset: Offset(0, 12),
        blurRadius: 32,
        color: Color(0x80000000),
      ),
    ],
  );

  final Color seal;
  final Color sealPressed;
  final Color sealText;
  final Color sealTint;
  final Color primaryPressed;
  final Color brandText;
  final Color link;
  final Color sun;
  final Color hairline;
  final Color ring;
  final Color pressed;
  final Color destructivePressed;
  final Color overlay;
  final Color chartBar;
  final Color logoMark;
  final List<BoxShadow> shadowFloat;
  final List<BoxShadow> shadowDialog;
  final List<BoxShadow> shadowPaper;

  Color get onSeal => const Color(0xFFFFFFFF);

  Color get coin => const Color(0xFFFFD23F);

  Color get coinEdge => const Color(0xFFE9B416);

  Color get coinInk => const Color(0xFF1A1650);

  Color get paper => const Color(0xFFFFFFFF);

  Color get paperInk => const Color(0xFF171A18);

  Color get paperMuted => const Color(0xFF5F6763);

  Color get paperPressed => const Color(0xFFF0F2F1);

  Color get paperSealInk => const Color(0xFFC7134D);

  @override
  AboutmeColors copyWith() => this;

  @override
  AboutmeColors lerp(AboutmeColors? other, double t) =>
      other == null || t < 0.5 ? this : other;
}

extension AboutmeTheme on BuildContext {
  ColorScheme get colors => Theme.of(this).colorScheme;

  AboutmeColors get brand => Theme.of(this).extension<AboutmeColors>()!;

  TextTheme get text => Theme.of(this).textTheme;
}
