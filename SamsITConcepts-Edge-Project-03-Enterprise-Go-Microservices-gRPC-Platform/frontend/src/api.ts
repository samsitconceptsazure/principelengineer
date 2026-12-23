export type Product={sku:string;name:string;price_minor:string;active:boolean;category:string;description:string}
export type Stock={sku:string;available:number}
export type Order={order_key:string;sku:string;quantity:number;status:'pending'|'completed'|'rejected';reason:string;unit_price_minor:string;total_minor:string;has_quote:boolean;created_at:string;updated_at:string}
export type Intent={order_key:string;sku:string;quantity:number}
export const money=(minor:string)=>new Intl.NumberFormat('en-IN',{style:'currency',currency:'INR'}).format(Number(minor)/100)
export const newKey=()=> 'pos-'+crypto.randomUUID();
export const validIntent=(i:Intent)=>/^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$/.test(i.order_key)&&/^[A-Z0-9][A-Z0-9_-]{2,31}$/.test(i.sku)&&Number.isInteger(i.quantity)&&i.quantity>=1&&i.quantity<=1000
export class APIError extends Error{constructor(public status:number,message:string,public requestId:string){super(message)}}
export async function api<T>(path:string,token:string,intent?:Intent):Promise<T>{
 const r=await fetch('/api/v1'+path,{method:intent?'POST':'GET',headers:{Authorization:'Bearer '+token,...(intent?{'Content-Type':'application/json'}:{})},body:intent?JSON.stringify(intent):undefined,signal:AbortSignal.timeout(9000)});
 const data=await r.json().catch(()=>({error:'Invalid gateway response'}));
 if(!r.ok)throw new APIError(r.status,data.error??r.statusText,r.headers.get('X-Request-ID')??'');
 return data as T;
}
