import 'package:flutter_test/flutter_test.dart';
import 'package:smartschool_mobile/core/geo.dart';

void main() {
  const schoolLat = -6.2088;
  const schoolLng = 106.8456;

  test('distance to itself is ~0', () {
    final d = haversineMeters(schoolLat, schoolLng, schoolLat, schoolLng);
    expect(d, lessThan(0.01));
  });

  test('distance ~111m for 0.001 degrees latitude', () {
    final d = haversineMeters(schoolLat, schoolLng, schoolLat + 0.001, schoolLng);
    expect(d, greaterThan(105));
    expect(d, lessThan(120));
  });

  test('inside radius vs outside radius', () {
    final inside = haversineMeters(schoolLat, schoolLng, schoolLat + 0.0005, schoolLng);
    expect(inside, lessThan(100)); // ~55m

    final outside = haversineMeters(schoolLat, schoolLng, schoolLat + 0.01, schoolLng);
    expect(outside, greaterThan(100)); // ~1.1 km
  });

  test('localDate formats as YYYY-MM-DD', () {
    final d = localDate(DateTime.utc(2026, 3, 7, 12));
    expect(RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(d), isTrue);
  });
}
