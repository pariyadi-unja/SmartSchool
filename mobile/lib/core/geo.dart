import 'dart:math' as math;

/// Server-authoritative geo checks happen on the backend; these helpers give
/// the user immediate feedback before a submission is queued.
double haversineMeters(double lat1, double lng1, double lat2, double lng2) {
  const earthRadiusM = 6371000.0;
  final rad = math.pi / 180;
  final phi1 = lat1 * rad;
  final phi2 = lat2 * rad;
  final dPhi = (lat2 - lat1) * rad;
  final dLambda = (lng2 - lng1) * rad;

  final a = math.sin(dPhi / 2) * math.sin(dPhi / 2) +
      math.cos(phi1) * math.cos(phi2) * math.sin(dLambda / 2) * math.sin(dLambda / 2);
  final c = 2 * math.atan2(math.sqrt(a), math.sqrt(1 - a));
  return earthRadiusM * c;
}

String localDate(DateTime now) {
  final local = now.toLocal();
  final month = local.month.toString().padLeft(2, '0');
  final day = local.day.toString().padLeft(2, '0');
  return '${local.year}-$month-$day';
}
