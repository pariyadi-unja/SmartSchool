import 'dart:convert';

import 'package:http/http.dart' as http;

import 'session_store.dart';

class ApiException implements Exception {
  ApiException(this.status, this.message);

  final int status;
  final String message;

  @override
  String toString() => message;
}

/// HTTP client for the Smart School API with automatic token refresh.
class ApiClient {
  ApiClient({String? baseUrl, http.Client? client})
      : baseUrl = baseUrl ?? defaultBaseUrl,
        _client = client ?? http.Client();

  static const defaultBaseUrl = String.fromEnvironment(
    'API_URL',
    defaultValue: 'http://10.0.2.2:8080/api/v1',
  );

  final String baseUrl;
  final http.Client _client;

  String? accessToken;
  String? refreshToken;

  Map<String, String> get _authHeaders => {
        if (accessToken != null) 'Authorization': 'Bearer $accessToken',
      };

  Future<Map<String, dynamic>> _decode(http.Response response) async {
    if (response.statusCode >= 300) {
      var message = response.reasonPhrase ?? 'Permintaan gagal';
      try {
        final body = jsonDecode(utf8.decode(response.bodyBytes));
        if (body is Map && body['message'] != null) message = body['message'] as String;
      } catch (_) {}
      throw ApiException(response.statusCode, message);
    }
    return jsonDecode(utf8.decode(response.bodyBytes)) as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> post(String path, Map<String, dynamic> body) async {
    final response = await _client.post(
      Uri.parse('$baseUrl$path'),
      headers: {'Content-Type': 'application/json', ..._authHeaders},
      body: jsonEncode(body),
    );
    return _decode(response);
  }

  Future<Map<String, dynamic>> patch(String path, Map<String, dynamic> body) async {
    final response = await _client.patch(
      Uri.parse('$baseUrl$path'),
      headers: {'Content-Type': 'application/json', ..._authHeaders},
      body: jsonEncode(body),
    );
    return _decode(response);
  }

  Future<Map<String, dynamic>> get(String path) async {
    final response = await _client.get(
      Uri.parse('$baseUrl$path'),
      headers: _authHeaders,
    );
    return _decode(response);
  }

  Future<Map<String, dynamic>> login(String username, String password) async {
    final data = await post('/auth/login', {'username': username, 'password': password});
    final session = data['session'] as Map<String, dynamic>;
    accessToken = session['access_token'] as String?;
    refreshToken = session['refresh_token'] as String?;
    return data['user'] as Map<String, dynamic>;
  }

  /// Tries a request; on 401 refreshes the session once and retries.
  Future<Map<String, dynamic>> getWithRetry(String path) async {
    try {
      return await get(path);
    } on ApiException catch (e) {
      if (e.status != 401 || !await _refresh()) rethrow;
      return get(path);
    }
  }

  Future<bool> _refresh() async {
    if (refreshToken == null) return false;
    try {
      final response = await _client.post(
        Uri.parse('$baseUrl/auth/refresh'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({'refresh_token': refreshToken}),
      );
      if (response.statusCode >= 300) return false;
      final data = jsonDecode(utf8.decode(response.bodyBytes)) as Map<String, dynamic>;
      final session = data['session'] as Map<String, dynamic>;
      accessToken = session['access_token'] as String?;
      refreshToken = session['refresh_token'] as String?;
      await SessionStore.saveTokens(accessToken!, refreshToken!);
      return true;
    } catch (_) {
      return false;
    }
  }

  Future<void> logout() async {
    try {
      await post('/auth/logout', {});
    } catch (_) {}
    accessToken = null;
    refreshToken = null;
  }
}
