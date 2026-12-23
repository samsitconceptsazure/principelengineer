import React,{useEffect,useState} from 'react';
import {createRoot} from 'react-dom/client';
import {APIError,buildBatch,money,readInventory,readSummary,readTransactions,sendBatch,type Product,type Transaction,type Snapshot} from './api';
import './style.css';
const newPrefix=()=> 'POS-'+crypto.randomUUID().replaceAll('-','').slice(0,16).toUpperCase();
const labelError=(e:unknown)=>e instanceof APIError?e.message+(e.requestID?' · request '+e.requestID.slice(0,8):''):e instanceof Error?e.message:'Unexpected error';
function Meter({label,value,max}:{label:string;value:number;max:number}){
 return <div className="meter"><div><span>{label}</span><strong>{value} / {max}</strong></div><div className="track"><div style={{width:Math.min(100,100*value/Math.max(1,max))+'%'}}/></div></div>
}
function App(){
 const [snapshot,setSnapshot]=useState<Snapshot|null>(null),[inventory,setInventory]=useState<Product[]>([]),[rows,setRows]=useState<Transaction[]>([]);
 const [filter,setFilter]=useState(''),[offset,setOffset]=useState(0),[revision,setRevision]=useState(0),[error,setError]=useState(''),[last,setLast]=useState('');
 const [sku,setSKU]=useState('QA-RACE'),[store,setStore]=useState('STORE-001'),[qty,setQty]=useState('1'),[count,setCount]=useState('8'),[prefix,setPrefix]=useState(newPrefix);
 const [busy,setBusy]=useState(false),[notice,setNotice]=useState(''),[formError,setFormError]=useState('');
 const [lastKeys,setLastKeys]=useState<string[]>([]);
 useEffect(()=>{
  const ctl=new AbortController();let timer:ReturnType<typeof setTimeout>;
  async function update(){
   try{const [s,p,t]=await Promise.all([readSummary(ctl.signal),readInventory(ctl.signal),readTransactions(filter,offset,ctl.signal)]);
    if(ctl.signal.aborted)return;
    setSnapshot(s);setInventory(p.items);setRows(t.items);setError('');setLast(new Date().toLocaleTimeString());
   }catch(e){if(!ctl.signal.aborted)setError(labelError(e));}
   if(!ctl.signal.aborted)timer=setTimeout(update,1200);
  }
  update();return()=>{ctl.abort();clearTimeout(timer);};
 },[filter,offset,revision]);
 async function submit(e:React.FormEvent){
  e.preventDefault();setBusy(true);setFormError('');setNotice('');
  try{const inputs=buildBatch(prefix,sku,store,qty,count);const result=await sendBatch(inputs);
   setLastKeys(result.items.map(t=>t.key));setNotice(`${result.items.length} durable transaction(s) accepted or replayed. Final outcomes appear in the journal.`);
   setFilter('');setOffset(0);setRevision(v=>v+1);
  }catch(e){setFormError(labelError(e));}finally{setBusy(false);}
 }
 const selected=inventory.find(p=>p.sku===sku),p=snapshot?.pool,t=snapshot?.totals;
 return <>
 <header><div className="brand"><div className="mark">S</div><div><strong>SamsITConcepts</strong><small>EDGE PLATFORM ENGINEERING</small></div></div><div className="connection"><span className={error?'dot bad':last?'dot good':'dot'}/>{error?'Data unavailable':last?'Connected':'Connecting'}<small>{last?'Last refresh '+last:''}</small></div></header>
 <main>
 <section className="heading"><div><p className="eyebrow">PROJECT 02 · RETAIL OPERATIONS</p><h1>Transaction processing engine</h1><p>Submit concurrent synthetic POS transactions and observe durable processing, inventory and worker capacity.</p></div><button className="secondary" onClick={()=>setRevision(v=>v+1)}>Refresh data</button></section>
 {error&&<div role="alert" className="alert">Connection error: {error}. Any displayed values are from the last successful refresh.</div>}
 <section className="stats"><article><span>Pending in database</span><strong>{t?.pending??'—'}</strong><small>Durable backlog</small></article><article><span>Completed</span><strong className="green">{t?.completed??'—'}</strong><small>Committed sales</small></article><article><span>Rejected</span><strong className="orange">{t?.rejected??'—'}</strong><small>Business decisions</small></article><article><span>Ledger revenue</span><strong>{t?money(t.revenue_minor):'—'}</strong><small>INR · synthetic</small></article></section>
 <div className="layout">
  <section className="panel"><div className="panel-head"><h2>POS transaction generator</h2><p>Each transaction has an independent idempotency key.</p></div>
  <form onSubmit={submit} className="form">
   <label>Product<select value={sku} onChange={e=>setSKU(e.target.value)} required>{inventory.length?inventory.map(x=><option key={x.sku} value={x.sku}>{x.sku} · {x.name} {x.active?'':'(inactive)'}</option>):<option value="QA-RACE">QA-RACE · scarce-stock lab</option>}</select></label>
   {selected&&<div className="product-info"><span>{money(selected.price_minor)} per unit</span><strong>{selected.stock.toLocaleString('en-IN')} units available</strong></div>}
   <label>Store ID<input value={store} onChange={e=>setStore(e.target.value)} required maxLength={32}/></label>
   <div className="two"><label>Quantity per transaction<input type="number" min={1} max={1000} value={qty} onChange={e=>setQty(e.target.value)} required/></label><label>Batch size<input type="number" min={1} max={100} value={count} onChange={e=>setCount(e.target.value)} required/></label></div>
   <label>Request key prefix<div className="keyrow"><input value={prefix} onChange={e=>setPrefix(e.target.value)} required maxLength={60}/><button type="button" className="secondary" onClick={()=>{setPrefix(newPrefix());setFormError('');setNotice('');}}>New keys</button></div></label>
   <small>Keep the same prefix and inputs to replay safely. New keys create new transactions.</small>
   {formError&&<div role="alert" className="alert">{formError}</div>}
   {notice&&<div role="status" className="success">{notice}<small>{lastKeys[0]}{lastKeys.length>1?' … '+lastKeys[lastKeys.length-1]:''}</small></div>}
   <button className="primary" disabled={busy||!!error||!snapshot}>{busy?'Submitting…':`Submit ${count||0} transaction(s)`}</button>
  </form></section>
  <section className="panel worker"><div className="panel-head"><h2>Worker pool</h2><p>Live process-local counters; poll every 1.2 seconds.</p></div>
  {p&&snapshot?<div className="workerbody"><Meter label="Active workers" value={p.active} max={p.workers}/><Meter label="Buffered jobs" value={p.queued} max={p.queue_capacity}/><Meter label="Database pending" value={t!.pending} max={snapshot.max_pending}/>
   <div className="detailgrid"><div><span>Peak active</span><strong>{p.peak_active}</strong></div><div><span>Attempts</span><strong>{p.attempts}</strong></div><div><span>Decisions</span><strong>{p.decisions}</strong></div><div><span>No-claim attempts</span><strong>{p.no_claim}</strong></div><div><span>Engine errors</span><strong>{p.errors}</strong></div></div><div className="hint"><strong>Concurrency guard</strong><p>Stock contention is resolved by PostgreSQL locks. The channel only schedules work; durable pending transactions survive a restart.</p></div>
  </div>:<p className="loading">Waiting for engine metrics…</p>}</section>
 </div>
 <section className="panel journal"><div className="journalhead"><div><h2>Transaction journal</h2><p>Newest submissions first · refreshes automatically</p></div><label>Status<select value={filter} onChange={e=>{setFilter(e.target.value);setOffset(0);}}><option value="">All statuses</option><option value="pending">Pending</option><option value="completed">Completed</option><option value="rejected">Rejected</option></select></label></div>
 <div className="tablewrap"><table><thead><tr><th>Request key / store</th><th>SKU</th><th className="num">Quantity</th><th>Status</th><th>Reason</th><th className="num">Total</th></tr></thead><tbody>{rows.length?rows.map(row=><tr key={row.id}><td><strong className="key">{row.key}</strong><small>{row.store} · {new Date(row.created_at).toLocaleTimeString()}</small></td><td>{row.sku}</td><td className="num">{row.quantity}</td><td><span className={'status '+row.status}>{row.status}</span></td><td>{row.reason?row.reason.replaceAll('_',' '):'—'}</td><td className="num">{money(row.total_minor)}</td></tr>):<tr><td colSpan={6} className="empty">No matching transactions. Submit a batch to begin.</td></tr>}</tbody></table></div>
 <div className="pagination"><span>{rows.length?offset+1+'–'+(offset+rows.length):'0'} shown</span><div><button className="secondary" disabled={!offset} onClick={()=>setOffset(x=>Math.max(0,x-20))}>Previous</button><button className="secondary" disabled={rows.length<20} onClick={()=>setOffset(x=>x+20)}>Next</button></div></div></section>
 <section className="panel inventory"><div className="panel-head"><h2>Inventory snapshot</h2><p>Current database stock — not a multi-store inventory ledger.</p></div><div className="tablewrap"><table><thead><tr><th>SKU</th><th>Product</th><th className="num">Unit price</th><th className="num">Stock</th><th>Status</th></tr></thead><tbody>{inventory.map(x=><tr key={x.sku}><td><strong>{x.sku}</strong></td><td>{x.name}</td><td className="num">{money(x.price_minor)}</td><td className={'num '+(x.stock<10?'orange':'')}>{x.stock.toLocaleString('en-IN')}</td><td>{x.active?'Active':'Inactive'}</td></tr>)}</tbody></table></div></section>
 <footer>Local training environment · Synthetic transactions only · No payment processing</footer>
 </main></>
}
createRoot(document.getElementById('root')!).render(<React.StrictMode><App/></React.StrictMode>);
