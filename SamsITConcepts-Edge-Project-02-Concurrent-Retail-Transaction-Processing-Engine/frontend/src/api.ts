export interface Input { key:string;sku:string;quantity:number;store:string }
export interface Transaction extends Input {id:number;status:'pending'|'completed'|'rejected';reason:string;total_minor:number;created_at:string;finished_at:string|null}
export interface Product{sku:string;name:string;price_minor:number;stock:number;active:boolean}
export interface Snapshot{
 totals:{pending:number;completed:number;rejected:number;revenue_minor:number};
 pool:{workers:number;queue_capacity:number;queued:number;scheduled:number;active:number;peak_active:number;attempts:number;decisions:number;no_claim:number;errors:number;running:boolean};
 max_pending:number
}
export class APIError extends Error {constructor(public status:number,message:string,public requestID?:string){super(message)}}
export async function request<T>(path:string,init?:RequestInit):Promise<T>{
 const response=await fetch(path,{...init,headers:{...(init?.body?{'Content-Type':'application/json'}:{}),...init?.headers}});
 if(!response.ok){const body=await response.json().catch(()=>null);throw new APIError(response.status,body?.error?.message??`HTTP ${response.status}`,body?.error?.request_id);}
 return response.json() as Promise<T>;
}
const base='/api/v1';
export const readSummary=(signal?:AbortSignal)=>request<Snapshot>(base+'/summary',{signal});
export const readInventory=(signal?:AbortSignal)=>request<{items:Product[]}>(base+'/inventory',{signal});
export const readTransactions=(status:string,offset:number,signal?:AbortSignal)=>request<{items:Transaction[];limit:number;offset:number}>(base+'/transactions?'+new URLSearchParams({status,limit:'20',offset:String(offset)}),{signal});
export const sendBatch=(items:Input[])=>request<{items:Transaction[]}>(base+'/transactions/batch',{method:'POST',body:JSON.stringify({items})});
export const money=(minor:number)=>new Intl.NumberFormat('en-IN',{style:'currency',currency:'INR'}).format(minor/100);
export function buildBatch(prefix:string,sku:string,store:string,quantity:string,count:string):Input[]{
 const q=Number(quantity),n=Number(count);
 if(!/^\d+$/.test(quantity)||!Number.isInteger(q)||q<1||q>1000)throw new Error('Quantity must be 1–1000.');
 if(!/^\d+$/.test(count)||!Number.isInteger(n)||n<1||n>100)throw new Error('Batch size must be 1–100.');
 if(!/^[A-Za-z0-9][A-Za-z0-9_-]{7,59}$/.test(prefix))throw new Error('Prefix must have 8–60 letters, numbers, hyphens or underscores.');
 if(!/^[A-Z0-9][A-Z0-9_-]{1,31}$/.test(store.trim().toUpperCase()))throw new Error('Invalid store ID.');
 if(!sku)throw new Error('Select a product.');
 return Array.from({length:n},(_,i)=>({key:prefix+'-'+String(i+1).padStart(3,'0'),sku,quantity:q,store:store.trim().toUpperCase()}));
}
