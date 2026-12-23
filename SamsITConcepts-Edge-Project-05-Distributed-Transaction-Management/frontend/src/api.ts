export type Scenario='normal'|'payment_decline'|'fulfillment_failure'
export type Intent={order_key:string;sku:string;quantity:number;scenario:Scenario}
export type Product={sku:string;name:string;category:string;price_minor:number;available:number;active:boolean}
export type State='reserve_pending'|'charge_pending'|'confirm_pending'|'refund_pending'|'release_pending'|'completed'|'rejected'|'compensated'
export type Saga=Intent&{state:State;reason:string;unit_price_minor:number;amount_minor:number;attempts:number;step_attempts:number;next_attempt_at:string;lease_until:string|null;request_id:string;last_error:string;created_at:string;updated_at:string}
export type History={id:number;from_state:string;to_state:string;action:string;detail:string;created_at:string}
export type Details={order:Saga;history:History[];reservation:{status:string;reason:string;quantity:number;unit_price_minor:number}|null;payment:{status:string;amount_minor:number}|null;inventory_status:string;payment_status:string}
export type Overview={pending:number;completed:number;rejected:number;compensated:number;retrying:number}
export const money=(n:number)=>new Intl.NumberFormat('en-IN',{style:'currency',currency:'INR'}).format(n/100)
export const newKey=()=> 'pos-'+crypto.randomUUID()
export const valid=(i:Intent)=>/^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$/.test(i.order_key)&&/^[A-Z0-9][A-Z0-9_-]{2,31}$/.test(i.sku)&&Number.isInteger(i.quantity)&&i.quantity>=1&&i.quantity<=1000
export const terminal=(s:State)=>['completed','rejected','compensated'].includes(s)
export const label=(s:string)=>s.replaceAll('_',' ')
export class APIError extends Error{constructor(public status:number,message:string,public requestId:string){super(message)}}
export async function api<T>(path:string,token:string,body?:unknown):Promise<T>{const r=await fetch('/api/v1'+path,{method:body===undefined?'GET':'POST',headers:{Authorization:'Bearer '+token,...(body===undefined?{}:{'Content-Type':'application/json'})},body:body===undefined?undefined:JSON.stringify(body),signal:AbortSignal.timeout(8000)});const d=await r.json().catch(()=>({error:'Invalid API response'}));if(!r.ok)throw new APIError(r.status,d.error??r.statusText,r.headers.get('X-Request-ID')??'');return d as T}
