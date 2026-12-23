export type Product={sku:string,name:string,category:string,price_minor:number,stock:number,version:number,updated_at:string}
export type Build={version:string,revision:string,os:string,architecture:string,go_version:string,pid:number,uid:number,hostname:string,uptime_seconds:number,db_pool_max:number,db_pool_total:number}
export class APIError extends Error{constructor(public status:number,message:string){super(message)}}
async function request<T>(path:string,token:string,method='GET',body?:unknown):Promise<T>{
 const res=await fetch(path,{method,headers:{...(token?{Authorization:'Bearer '+token}:{}),...(body?{'Content-Type':'application/json'}:{})},...(body?{body:JSON.stringify(body)}:{}),cache:'no-store',signal:AbortSignal.timeout(5000)})
 if(!res.ok){let message='HTTP '+res.status;try{const j=await res.json();message+=': '+(j.error??'request failed')}catch{}throw new APIError(res.status,message)}
 return res.json() as Promise<T>
}
export const read=<T>(path:string,token='')=>request<T>(path,token)
export const updateStock=(sku:string,stock:number,expectedVersion:number,token:string)=>request<Product>('/api/v1/products/'+encodeURIComponent(sku)+'/stock',token,'PATCH',{stock,expected_version:expectedVersion})
export const inr=(n:number)=>new Intl.NumberFormat('en-IN',{style:'currency',currency:'INR'}).format(n/100)
