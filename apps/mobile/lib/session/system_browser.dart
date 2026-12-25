import 'package:flutter/services.dart';
import 'package:flutter_web_auth_2/flutter_web_auth_2.dart';

class BrowserCancelled implements Exception {
  const BrowserCancelled();
}

class BrowserFailed implements Exception {
  const BrowserFailed();
}

abstract interface class SystemBrowser {
  Future<Uri> authorize(Uri address, {required Uri callback});
}

class WebAuthBrowser implements SystemBrowser {
  const WebAuthBrowser();

  @override
  Future<Uri> authorize(Uri address, {required Uri callback}) async {
    final isClaimed = callback.scheme == 'https';
    try {
      final result = await FlutterWebAuth2.authenticate(
        url: address.toString(),
        callbackUrlScheme: callback.scheme,
        options: FlutterWebAuth2Options(
          preferEphemeral: false,
          httpsHost: isClaimed ? callback.host : null,
          httpsPath: isClaimed ? callback.path : null,
        ),
      );
      return Uri.parse(result);
    } on PlatformException catch (error) {
      if (error.code == 'CANCELED') throw const BrowserCancelled();
      throw const BrowserFailed();
    } on Object {
      throw const BrowserFailed();
    }
  }
}
