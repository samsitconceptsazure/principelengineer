export type Service='catalog'|'inventory'|'pricing'
export type Source='live'|'stale'|'unavailable'
export type Dependency={source:Source;age_ms:number|null;error?:string}
export type Item={sku:string;name:string;category:string;active:boolean;available:number|null;price_minor:number|null;currency:string|null;inventory_source:Source;price_source:Source}
export type Catalog={items:Item[];dependencies:Record<Service,Dependency>;degraded:boolean;error?:string}
export type Quote={sku:string;quantity:number;eligible:boolean;reason:string;total_minor:number|null;currency:string|null;dependencies:Record<Service,Dependency>}
export type Stats={state:'closed'|'open'|'half_open';open_remaining_ms:number;consecutive_failures:number;calls:number;attempts:number;retries:number;successes:number;failures:number;timeouts:number;non_retryable:number;cancelled:number;open_rejected:number;bulkhead_rejected:number;open_transitions:number;half_open_transitions:number;close_transitions:number;cache_hits:number;in_flight:number;peak_in_flight:number;last_latency_ms:number;last_error:string}
export type FaultMode='normal'|'delay'|'unavailable'|'flaky'|'bad_request'|'malformed'
export type Fault={mode:FaultMode;delay_ms:number;failures:number}
export const money=(n:number|null)=>n===null?'—':new Intl.NumberFormat('en-IN',{style:'currency',currency:'INR'}).format(n/100)
export const stock=(n:number|null)=>n===null?'Unknown':n.toLocaleString('en-IN')
export const validQuote=(sku:string,qty:number)=>/^[A-Z0-9][A-Z0-9_-]{2,31}$/.test(sku)&&Number.isInteger(qty)&&qty>=1&&qty<=1000
export class APIError extends Error{constructor(public code:number,message:string,public requestID:string){super(message)}}
export async function api<T>(path:string,token:string,body?:unknown,options:{allow?:number[];lab?:string}={}):Promise<{status:number;data:T;requestID:string;elapsed:number}>{const start=performance.now();const r=await fetch('/api/v1'+path,{method:body===undefined?'GET':'POST',headers:{Authorization:'Bearer '+token,...(body===undefined?{}:{'Content-Type':'application/json'}),...(options.lab?{'X-Lab-Token':options.lab}:{})},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(8000)});const data=await r.json().catch(()=>({error:'Invalid response'}));const requestID=r.headers.get('X-Request-ID')??'';if(!r.ok&&!options.allow?.includes(r.status))throw new APIError(r.status,data.error??r.statusText,requestID);return{status:r.status,data:data as T,requestID,elapsed:Math.round(performance.now()-start)}}
