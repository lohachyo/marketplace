const API = '/api';

function getAuthHeaders(): Record<string, string> {
  const token = localStorage.getItem('token');
  return token ? { 'Authorization': `Bearer ${token}` } : {};
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const res = await fetch(API + path, {
    ...options,
    headers: {
      ...getAuthHeaders(),
      ...(options.headers as Record<string, string> || {})
    } as HeadersInit,
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ message: res.statusText }));
    throw new Error(err.message || 'Request failed');
  }
  
  if (res.status === 204) return null as unknown as T;
  return res.json();
}

export const api = {
  register: (email: string, password: string) =>
    request<{ access_token: string; refresh_token: string }>('/auth/register', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password }),
    }),
  login: (email: string, password: string) =>
    request<{ access_token: string; refresh_token: string }>('/auth/login', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password }),
    }),
  me: () => request<{ id: string; email: string; created_at: string }>('/auth/me'),
  categories: () => request<{ id: number; name: string }[]>('/categories'),
  products: (params: Record<string, string> = {}) => {
    const qs = new URLSearchParams(params).toString();
    return request<{ data: any[]; total: number; has_more: boolean }>(`/products?${qs}`);
  },
  product: (id: string) => request<any>(`/products/${id}`),
  createProduct: (data: any) =>
    request<any>('/products', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    }),
  updateProduct: (id: string, data: any) =>
    request<any>(`/products/${id}`, {
      method: 'PUT', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    }),
  deleteProduct: (id: string) => request<void>(`/products/${id}`, { method: 'DELETE' }),
  myProducts: () => request<any[]>('/products/me'),
  uploadImage: (productId: string, file: File) => {
    const fd = new FormData();
    fd.append('image', file);
    return request<any>(`/products/${productId}/images`, { method: 'POST', body: fd });
  },
  deleteImage: (productId: string, imageId: string) =>
    request<void>(`/products/${productId}/images/${imageId}`, { method: 'DELETE' }),
};