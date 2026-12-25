import '../api/operation.dart';
import '../repositories/proposal_repository.dart';
import '../repositories/track_repository.dart';

final OperationTable shippingOperations = OperationTable.merged(const [
  trackOperations,
  proposalOperations,
]);
