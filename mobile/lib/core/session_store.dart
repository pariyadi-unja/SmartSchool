import 'dart:convert';

import 'package:shared_preferences/shared_preferences.dart';

class User {
  User({required this.id, required this.username, required this.displayName, required this.roles});

  factory User.fromJson(Map<String, dynamic> json) => User(
        id: json['id'] as String,
        username: json['username'] as String? ?? '',
        displayName: json['display_name'] as String? ?? json['username'] as String? ?? '',
        roles: (json['roles'] as List<dynamic>? ?? []).cast<String>(),
      );

  final String id;
  final String username;
  final String displayName;
  final List<String> roles;

  Map<String, dynamic> toJson() => {
        'id': id,
        'username': username,
        'display_name': displayName,
        'roles': roles,
      };
}

class Session {
  Session({required this.accessToken, required this.refreshToken, required this.user});

  final String accessToken;
  final String refreshToken;
  final User user;
}

/// Persists tokens and the user profile locally (MVP storage; switch to
/// flutter_secure_storage before production).
class SessionStore {
  static const _keyAccess = 'ss_access';
  static const _keyRefresh = 'ss_refresh';
  static const _keyUser = 'ss_user';

  static Future<Session?> load() async {
    final prefs = await SharedPreferences.getInstance();
    final access = prefs.getString(_keyAccess);
    final refresh = prefs.getString(_keyRefresh);
    final userRaw = prefs.getString(_keyUser);
    if (access == null || refresh == null || userRaw == null) return null;
    return Session(
      accessToken: access,
      refreshToken: refresh,
      user: User.fromJson(jsonDecode(userRaw) as Map<String, dynamic>),
    );
  }

  static Future<void> save(Session session) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_keyAccess, session.accessToken);
    await prefs.setString(_keyRefresh, session.refreshToken);
    await prefs.setString(_keyUser, jsonEncode(session.user.toJson()));
  }

  static Future<void> saveTokens(String access, String refresh) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_keyAccess, access);
    await prefs.setString(_keyRefresh, refresh);
  }

  static Future<void> clear() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_keyAccess);
    await prefs.remove(_keyRefresh);
    await prefs.remove(_keyUser);
  }
}
