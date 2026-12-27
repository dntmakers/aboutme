import '../api/generated/operations.dart';
import '../api/operation.dart';

final OperationTable shippingOperations = OperationTable({
  for (final operation in generatedOperations)
    operation.id: OperationShape(
      id: operation.id,
      method: operation.method.wire,
      path: operation.path,
      needsSession: operation.auth == ApiAuth.nativeBearer,
      successStatuses: operation.successStatuses,
      requestMediaType: operation.requestMediaType,
      check: operation.decodeResponse,
    ),
});
