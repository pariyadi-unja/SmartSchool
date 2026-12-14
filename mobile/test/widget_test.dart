import 'package:flutter_test/flutter_test.dart';
import 'package:smartschool_mobile/core/session_store.dart';

void main() {
  test('User parses API payload', () {
    final user = User.fromJson({
      'id': 'u-1',
      'username': 'guru1',
      'display_name': 'Guru Satu',
      'roles': ['guru'],
    });

    expect(user.id, 'u-1');
    expect(user.displayName, 'Guru Satu');
    expect(user.roles, ['guru']);

    final json = user.toJson();
    expect(User.fromJson(json).toJson(), json);
  });
}
