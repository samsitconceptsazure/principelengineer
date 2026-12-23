export type Product={sku:string;name:string;category:string;price_minor:number;available:number;active:boolean}
export type Intent={order_key:string;sku:string;quantity:number}
export type Order=Intent & {status:'queued'|'completed'|'rejected'|'failed';reason:string;unit_price_minor:number;total_minor:number;current_event_id:string;generation:number;request_id:string;created_at:string;updated_at:string}
export type EventRow={event_id:string;event_type:string;order_key:string;payload:Record<string,unknown>;created_at:string;published_at:string|null}
export type Dead={dead_id:string;event_id:string;order_key:string;reason:string;deliveries:number;created_at:string}
export type Overview={queued:number;completed:number;rejected:number;failed:number;outbox_pending:number;outbox_published:number;inbox_processed:number;dead_letters:number}
export const money=(minor:number)=>new Intl.NumberFormat('en-IN',{style:'currency',currency:'INR'}).format(minor/100)
export const newKey=()=> 'pos-'+crypto.randomUUID()
export const validIntent=(i:Intent)=>/^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$/.test(i.order_key)&&/^[A-Z0-9][A-Z0-9_-]{2,31}$/.test(i.sku)&&Number.isInteger(i.quantity)&&i.quantity>=1&&i.quantity<=1000
export class APIError extends Error{constructor(public status:number,message:string,public requestId:string){super(message)}}
export async function api<T>(path:string,token:string,body?:unknown):Promise<T>{
 const r=await fetch('/api/v1'+path,{method:body===undefined?'GET':'POST',headers:{Authorization:'Bearer '+token,...(body===undefined?{}:{'Content-Type':'application/json'})},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(8000)})
 const data=await r.json().catch(()=>({error:'Invalid API response'}));if(!r.ok)throw new APIError(r.status,data.error??r.statusText,r.headers.get('X-Request-ID')??'');return data as T
}
export const short=(s:string)=>s.length>14?s.slice(0,12)+'…':s
