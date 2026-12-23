export interface Product { id: number; sku: string; name: string; description: string; category: string; price_minor: number; stock: number; active: boolean; version: number; created_at: string; updated_at: string }
export type ProductInput = Pick<Product,'sku'|'name'|'description'|'category'|'price_minor'|'stock'|'active'>;
export interface Page { items: Product[]; total: number; limit: number; offset: number }
export class APIError extends Error { constructor(public status: number, message: string, public requestID?: string) { super(message); } }
export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, { ...init, headers: { ...(init?.body ? {'Content-Type':'application/json'} : {}), ...init?.headers } });
  if (!response.ok) {
    const data = await response.json().catch(() => null);
    throw new APIError(response.status, data?.error?.message ?? `HTTP ${response.status}`, data?.error?.request_id);
  }
  if(response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}
const base = '/api/v1/products';
export function listProducts(search: string, category: string, offset: number, limit: number, signal?:AbortSignal) {
  return request<Page>(base+'?'+new URLSearchParams({q:search,category,offset:String(offset),limit:String(limit)}), {signal});
}
export function getProduct(id:number) {return request<Product>(base+'/'+id);}
export function createProduct(input:ProductInput) {return request<Product>(base,{method:'POST',body:JSON.stringify(input)});}
export function updateProduct(id:number,input:ProductInput,version:number) {return request<Product>(base+'/'+id,{method:'PUT',body:JSON.stringify({...input,version})});}
export function deleteProduct(id:number,version:number) {return request<void>(base+'/'+id+'?version='+version,{method:'DELETE'});}
export function priceText(minor:number) {return new Intl.NumberFormat('en-IN',{style:'currency',currency:'INR'}).format(minor/100);}
export function parsePrice(s:string) {
  if (!/^\d{1,7}(\.\d{1,2})?$/.test(s)) throw new Error('Enter an INR price with up to two decimal places.');
  const [whole,fraction=''] = s.split('.');
  const value = Number(whole)*100 + Number((fraction+'00').slice(0,2));
  if(value>100000000) throw new Error('Maximum price is ₹10,00,000.');
  return value;
}
