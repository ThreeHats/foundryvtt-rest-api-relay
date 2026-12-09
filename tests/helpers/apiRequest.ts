/**
 * The request shape every suite uses.
 *
 * URL, query, headers and body stay separate rather than pre-joined, because
 * captureExample renders the same object into a curl, Python, JavaScript and
 * TypeScript sample. A hand-built URL string could not be taken apart again.
 */

import axios, { AxiosRequestConfig, Method } from 'axios';

export interface ApiRequestConfig {
  url: {
    raw: string;
    host: string[];
    path: string[];
    query?: Array<{
      key: string;
      value: string;
      description?: string;
      disabled?: boolean;
    }>;
  };
  method: Method;
  header?: Array<{
    key: string;
    value: string;
    type?: string;
  }>;
  body?: {
    mode: 'raw';
    raw?: string;
  };
  data?: any; // Send an object as-is, instead of body.raw
}

export interface ApiResponse<T = any> {
  data: T;
  status: number;
  statusText: string;
  headers: any;
  config: AxiosRequestConfig;
}

/** Send the request. Any status resolves; nothing here throws on 4xx or 5xx. */
export async function makeRequest(config: ApiRequestConfig): Promise<ApiResponse> {
  let fullUrl = config.url.raw;
  
  if (config.url.query && config.url.query.length > 0) {
    try {
      const url = new URL(fullUrl);
      const activeParams = config.url.query.filter(q => !q.disabled);
      
      if (activeParams.length > 0) {
        activeParams.forEach(q => {
          url.searchParams.append(q.key, q.value);
        });
        fullUrl = url.toString();
      }
    } catch (error) {
      // A relative URL: URL() cannot parse it, so append by hand.
      const activeParams = config.url.query.filter(q => !q.disabled);
      if (activeParams.length > 0) {
        const separator = fullUrl.includes('?') ? '&' : '?';
        const queryParams = activeParams
          .map(q => `${encodeURIComponent(q.key)}=${encodeURIComponent(q.value)}`)
          .join('&');
        fullUrl = `${fullUrl}${separator}${queryParams}`;
      }
    }
  }

  const headers: Record<string, string> = {};
  if (config.header) {
    config.header.forEach(h => {
      headers[h.key] = h.value;
    });
  }

  let data: any = undefined;
  if (config.body?.mode === 'raw' && config.body.raw) {
    try {
      data = JSON.parse(config.body.raw);
    } catch {
      data = config.body.raw;
    }
  } else if (config.data) {
    data = config.data;
  }

  const axiosConfig: AxiosRequestConfig = {
    url: fullUrl,
    method: config.method,
    headers,
    data,
    timeout: 120000,
    validateStatus: () => true // Suites assert on the status, so never throw
  };

  const response = await axios.request(axiosConfig);

  return {
    data: response.data,
    status: response.status,
    statusText: response.statusText,
    headers: response.headers,
    config: response.config
  };
}

function escapeRegex(str: string): string {
  return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

/** Substitute every `{{name}}` placeholder in the config. */
export function replaceVariables(
  config: ApiRequestConfig, 
  variables: Record<string, string>
): ApiRequestConfig {
  const configStr = JSON.stringify(config);
  let replaced = configStr;
  
  for (const [key, value] of Object.entries(variables)) {
    const escapedKey = escapeRegex(key);
    replaced = replaced.replace(new RegExp(`{{${escapedKey}}}`, 'g'), value);
  }
  
  return JSON.parse(replaced);
}
