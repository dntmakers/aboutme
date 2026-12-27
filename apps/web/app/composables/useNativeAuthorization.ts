import type {
  NativeAuthorizeRequest,
  NativePlatform,
  NativePurpose,
} from '../utils/nativeApp';

export interface NativeAuthorizationView {
  readonly platform: NativePlatform;
  readonly purpose: NativePurpose;
  readonly reauthRequired: boolean;
}

export type NativeDecision = 'approve' | 'deny';

export type NativeAuthorizationError
  = 'session-required' | 'reauth-required' | 'invalid-request'
    | 'csrf-rejected' | 'off' | 'rate-limited' | 'unavailable';

export class NativeAuthorizationFailure extends Error {
  readonly kind: NativeAuthorizationError;

  constructor(kind: NativeAuthorizationError) {
    super(`native authorization failed: ${kind}`);
    this.name = 'NativeAuthorizationFailure';
    this.kind = kind;
  }
}

const ENDPOINT = '/api/v1/auth/native/authorization';

function mapError(error: unknown): NativeAuthorizationFailure {
  const value = (error ?? {}) as {
    statusCode?: number;
    data?: { error?: { code?: string } };
  };
  const status = value.statusCode;
  const code = value.data?.error?.code;
  let kind: NativeAuthorizationError = 'unavailable';
  if (status === 401 && code === 'session_required') kind = 'session-required';
  else if (status === 403 && code === 'reauth_required') {
    kind = 'reauth-required';
  } else if (status === 403 && code === 'csrf_rejected') {
    kind = 'csrf-rejected';
  } else if (status === 400 && code === 'native_request_invalid') {
    kind = 'invalid-request';
  } else if (status === 404 && code === 'not_found') kind = 'off';
  else if (status === 429) kind = 'rate-limited';
  return new NativeAuthorizationFailure(kind);
}

function dataOf(response: unknown): Record<string, unknown> {
  const data = (response as { data?: unknown } | null)?.data;
  return typeof data === 'object' && data !== null
    ? data as Record<string, unknown>
    : {};
}

export interface UseNativeAuthorization {
  get(request: NativeAuthorizeRequest): Promise<NativeAuthorizationView>;
  decide(
    request: NativeAuthorizeRequest,
    decision: NativeDecision,
    csrfToken: string,
  ): Promise<{ readonly redirectTo: string }>;
}

export function useNativeAuthorization(): UseNativeAuthorization {
  async function get(
    request: NativeAuthorizeRequest,
  ): Promise<NativeAuthorizationView> {
    let response: unknown;
    try {
      response = await $fetch<unknown>(ENDPOINT, {
        query: { ...request },
        credentials: 'include',
        cache: 'no-store',
        retry: 0,
      });
    } catch (error) {
      throw mapError(error);
    }
    const { platform, purpose, reauthRequired } = dataOf(response);
    if (
      platform !== request.platform
      || purpose !== request.purpose
      || typeof reauthRequired !== 'boolean'
    ) {
      throw new NativeAuthorizationFailure('unavailable');
    }
    return {
      platform: request.platform,
      purpose: request.purpose,
      reauthRequired,
    };
  }

  async function decide(
    request: NativeAuthorizeRequest,
    decision: NativeDecision,
    csrfToken: string,
  ): Promise<{ readonly redirectTo: string }> {
    let response: unknown;
    try {
      response = await $fetch<unknown>(ENDPOINT, {
        method: 'POST',
        credentials: 'include',
        retry: 0,
        headers: {
          'Content-Type': 'application/json',
          'X-CSRF-Token': csrfToken,
        },
        body: {
          clientId: request.client_id,
          redirectUri: request.redirect_uri,
          responseType: request.response_type,
          codeChallenge: request.code_challenge,
          codeChallengeMethod: request.code_challenge_method,
          state: request.state,
          platform: request.platform,
          purpose: request.purpose,
          decision,
        },
      });
    } catch (error) {
      throw mapError(error);
    }
    const { redirectTo } = dataOf(response);
    if (typeof redirectTo !== 'string' || redirectTo === '') {
      throw new NativeAuthorizationFailure('unavailable');
    }
    return { redirectTo };
  }

  return { get, decide };
}
