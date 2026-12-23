export type Product={sku:string,name:string,category:string,price_minor:number,stock:number}
export type Attempt={target:string,status:number,error?:string,elapsed_ms:number}
export type Catalog={items:Product[],served_by:string,attempts:Attempt[],error?:string}
export type Probe={target:string,addresses:string[],dns_ms:number,tcp_ms:number,tls_ms:number,http_ms:number,tls_version?:string,http_status:number,stage:string,error?:string}
export async function read<T>(path:string,token='',allowed:number[]=[200]):Promise<T>{const r=await fetch(path,{headers:token?{Authorization:'Bearer '+token}:{},cache:'no-store',signal:AbortSignal.timeout(4000)});if(!allowed.includes(r.status))throw new Error('HTTP '+r.status);return r.json() as Promise<T>}
export const catalog=(token:string)=>read<Catalog>('/api/v1/catalog',token,[200,502,503])
export const inr=(n:number)=>new Intl.NumberFormat('en-IN',{style:'currency',currency:'INR'}).format(n/100)
export const ms=(n:number)=>n<0?'Not reached':n+' ms'
