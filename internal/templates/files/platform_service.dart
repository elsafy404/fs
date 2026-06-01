import 'package:open_filex/open_filex.dart';

class PlatformService {
  static Future<bool> openFile(String path) async {
    final result = await OpenFilex.open(path);
    return result.type == ResultType.done;
  }

  static Future<bool> openFolder(String path) async {
    final result = await OpenFilex.open(path);
    return result.type == ResultType.done;
  }
}
