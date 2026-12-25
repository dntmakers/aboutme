function proofDir(variable: string, containerPath: string): string {
  if (process.env.ABOUTME_PROOF_NATIVE !== '1') return containerPath;
  const path = process.env[variable] ?? '';
  if (!path.startsWith('/')) throw new Error(`${variable} must be an absolute path`);
  return path;
}

export const INPUT_DIR = proofDir('ABOUTME_PROOF_INPUT_DIR', '/uat-input');
export const EVIDENCE_DIR = proofDir('ABOUTME_PROOF_EVIDENCE_DIR', '/evidence');
export const TEMP_DIR = proofDir('ABOUTME_PROOF_TEMP_DIR', '/tmp');
export const MCP_BROWSER_DIR = proofDir('ABOUTME_PROOF_MCP_BROWSER_DIR', '/mcp-browser');
export const MCP_CREDENTIAL_FILE = proofDir(
  'ABOUTME_PROOF_MCP_CREDENTIAL_FILE', '/mcp-credentials/login.env',
);

export const REQUEST_CREDENTIAL_FILE = '/mcp-credentials/login.env';
export const REQUEST_RESULT_FILE = '/mcp-browser/browser-result.json';

export function inputPath(name: string): string {
  return `${INPUT_DIR}/${name}`;
}

export function evidencePath(name: string): string {
  return `${EVIDENCE_DIR}/${name}`;
}
