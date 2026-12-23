import React, {useEffect, useState} from 'react';
import {createRoot} from 'react-dom/client';
import {APIError, createProduct, deleteProduct, getProduct, listProducts, parsePrice, priceText, updateProduct, type Page, type Product, type ProductInput} from './api';
import './style.css';

type Draft = {sku:string; name:string; description:string; category:string; price:string; stock:string; active:boolean};
const empty:Draft = {sku:'',name:'',description:'',category:'',price:'',stock:'0',active:true};
const draftOf = (p:Product):Draft => ({sku:p.sku,name:p.name,description:p.description,category:p.category,price:(p.price_minor/100).toFixed(2),stock:String(p.stock),active:p.active});
const errorText = (e:unknown) => e instanceof APIError ? e.message+(e.requestID?' (request '+e.requestID.slice(0,8)+')':'') : e instanceof Error ? e.message : 'Unexpected error';
function Editor({product,onClose,onSaved}:{product:Product|null;onClose:()=>void;onSaved:(text:string)=>void}) {
  const [draft,setDraft]=useState<Draft>(product?draftOf(product):empty);
  const [version,setVersion]=useState(product?.version??0);
  const [error,setError]=useState(''); const [busy,setBusy]=useState(false); const [stale,setStale]=useState(false);
  const set=(key:keyof Draft,value:string|boolean)=>setDraft(d=>({...d,[key]:value}));
  async function submit(e:React.FormEvent) {
    e.preventDefault();setError('');setBusy(true);
    try {
      if (!/^\d+$/.test(draft.stock)||Number(draft.stock)>1000000) throw new Error('Stock must be a whole number between 0 and 1,000,000.');
      const input:ProductInput={sku:draft.sku.trim(),name:draft.name.trim(),description:draft.description.trim(),category:draft.category.trim(),price_minor:parsePrice(draft.price),stock:Number(draft.stock),active:draft.active};
      if (product) await updateProduct(product.id,input,version); else await createProduct(input);
      onSaved(product?'Product updated.':'Product created.');
    } catch(e){setError(errorText(e));setStale(e instanceof APIError&&e.status===409&&e.message.includes('reload'));} finally{setBusy(false);}
  }
  async function reload() {
    if(!product)return;setBusy(true);
    try {const p=await getProduct(product.id);setDraft(draftOf(p));setVersion(p.version);setStale(false);setError('');}
    catch(e){setError(errorText(e));}
    finally{setBusy(false);}
  }
  return <aside className="editor" aria-label={product?'Edit product':'New product'}>
    <div className="editor-head"><div><p className="eyebrow">CATALOG MANAGEMENT</p><h2>{product?'Edit product':'Add product'}</h2></div><button aria-label="Close editor" className="quiet" onClick={onClose} disabled={busy}>Close</button></div>
    <form onSubmit={submit} className="fields">
      <label>SKU<input autoFocus value={draft.sku} onChange={e=>set('sku',e.target.value)} required minLength={3} maxLength={32} placeholder="GRC-005"/></label>
      <label>Product name<input value={draft.name} onChange={e=>set('name',e.target.value)} required minLength={2} maxLength={120} placeholder="Product name"/></label>
      <label>Category<input value={draft.category} onChange={e=>set('category',e.target.value)} required minLength={2} maxLength={60} list="categories" placeholder="Grocery"/></label>
      <div className="two"><label>Price (INR)<input inputMode="decimal" value={draft.price} onChange={e=>set('price',e.target.value)} required placeholder="99.00"/></label><label>Stock<input inputMode="numeric" value={draft.stock} onChange={e=>set('stock',e.target.value)} required/></label></div>
      <label>Description<textarea value={draft.description} onChange={e=>set('description',e.target.value)} maxLength={500} rows={3}/></label>
      <label className="check"><input type="checkbox" checked={draft.active} onChange={e=>set('active',e.target.checked)}/> Active product</label>
      {product&&<p className="small">Product #{product.id} · Version {version}</p>}
      {error&&<div className="error" role="alert">{error}{stale&&<button type="button" onClick={reload} disabled={busy}>Reload latest product</button>}</div>}
      <button className="primary" disabled={busy||stale}>{busy?'Saving…':product?'Save changes':'Create product'}</button>
    </form>
  </aside>
}
const limit=10;
function App(){
  const [search,setSearch]=useState('');const [category,setCategory]=useState('');
  const [filter,setFilter]=useState({q:'',category:''}); const [offset,setOffset]=useState(0);
  const [page,setPage]=useState<Page|null>(null); const [loading,setLoading]=useState(true);
  const [error,setError]=useState('');const [notice,setNotice]=useState('');const [revision,setRevision]=useState(0);
  const [editor,setEditor]=useState<{product:Product|null}|null>(null);
  const [deleting,setDeleting]=useState<Product|null>(null);const [deleteBusy,setDeleteBusy]=useState(false);const [deleteError,setDeleteError]=useState('');
  useEffect(()=>{
    const controller=new AbortController();setLoading(true);setError('');
    listProducts(filter.q,filter.category,offset,limit,controller.signal).then(p=>{
      if(controller.signal.aborted)return;
      if(offset>0&&p.items.length===0){setOffset(Math.max(0,offset-limit));return;}
      setPage(p);setLoading(false);
    }).catch(e=>{if(!controller.signal.aborted){setError(errorText(e));setLoading(false);setPage(null);}});
    return ()=>controller.abort();
  },[filter,offset,revision]);
  function refresh(){setRevision(v=>v+1);}
  function saved(text:string){setNotice(text);setEditor(null);refresh();}
  async function remove(){if(!deleting)return;setDeleteBusy(true);setDeleteError('');try{await deleteProduct(deleting.id,deleting.version);setDeleting(null);setNotice('Product deleted.');refresh();}catch(e){setDeleteError(errorText(e));refresh();}finally{setDeleteBusy(false);}}
  const rows=page?.items??[];
  return <>
    <header className="header"><div className="brand"><span className="mark">S</span><div><strong>SamsITConcepts</strong><small>EDGE PLATFORM ENGINEERING</small></div></div><span className="project">Project 01 · Retail catalog</span></header>
    <main>
      <div className="intro"><div><p className="eyebrow">RETAIL OPERATIONS / PRODUCT CATALOG</p><h1>Product catalog</h1><p>Manage stock, prices and product details for the retail platform.</p></div><button className="primary" disabled={!!editor||!!deleting} onClick={()=>{setNotice('');setEditor({product:null});}}>+ Add product</button></div>
      <div className="summary"><div><p>Matching products</p><strong>{loading?'—':page?.total??'—'}</strong></div><div><p>Active on this page</p><strong>{loading||!page?'—':rows.filter(p=>p.active).length}</strong></div><div><p>Low stock on this page</p><strong>{loading||!page?'—':rows.filter(p=>p.stock<10).length}</strong><small>Below 10 units</small></div><div><p>Currency</p><strong>INR</strong><small>Prices stored in paise</small></div></div>
      <div className={editor?'workspace editing':'workspace'}>
      <section className="panel" aria-label="Products">
        <form className="toolbar" onSubmit={e=>{e.preventDefault();setOffset(0);setFilter({q:search,category});}}>
          <label>Search<input placeholder="Search product name or SKU" value={search} onChange={e=>setSearch(e.target.value)} maxLength={120}/></label>
          <label>Category<input placeholder="All categories" value={category} onChange={e=>setCategory(e.target.value)} list="categories" maxLength={60}/></label>
          <button className="secondary">Apply</button>
          <button type="button" className="quiet" onClick={()=>{setSearch('');setCategory('');setOffset(0);setFilter({q:'',category:''});}}>Clear</button>
        </form>
        <datalist id="categories">{['Grocery','Beverages','Household','Personal care','Electronics','Stationery'].map(c=><option key={c} value={c}/>)}</datalist>
        {notice&&<div className="notice" role="status">{notice}<button className="quiet" onClick={()=>setNotice('')}>Dismiss</button></div>}
        {error&&<div className="error" role="alert">Catalog unavailable: {error} <button className="secondary" onClick={refresh}>Retry</button></div>}
        <div className="table-wrap" aria-busy={loading}>
          <table><thead><tr><th>Product / SKU</th><th>Category</th><th className="num">Price</th><th className="num">Stock</th><th>Status</th><th>Actions</th></tr></thead>
          <tbody>{loading?<tr><td colSpan={6} className="empty">Loading catalog…</td></tr>:rows.length===0?<tr><td colSpan={6} className="empty">{error?'No data available.':'No matching products.'}</td></tr>:rows.map(p=><tr key={p.id}><td><strong>{p.name}</strong><span className="sku">{p.sku}</span></td><td>{p.category}</td><td className="num">{priceText(p.price_minor)}</td><td className={'num '+(p.stock<10?'low':'')}>{p.stock}</td><td><span className={'status '+(p.active?'active':'inactive')}>{p.active?'Active':'Inactive'}</span></td><td><div className="actions"><button className="quiet" disabled={!!editor||!!deleting} onClick={()=>{setNotice('');setEditor({product:p});}}>Edit</button><button className="danger-link" disabled={!!editor||!!deleting} onClick={()=>{setDeleteError('');setDeleting(p);}}>Delete</button></div></td></tr>)}</tbody></table>
        </div>
        <div className="pagination"><span>{page&&page.total>0?`${page.offset+1}–${page.offset+rows.length} of ${page.total}`:'0 products'}</span><div><button className="secondary" disabled={loading||offset===0} onClick={()=>setOffset(o=>Math.max(0,o-limit))}>Previous</button><button className="secondary" disabled={loading||!page||offset+limit>=page.total} onClick={()=>setOffset(o=>o+limit)}>Next</button></div></div>
      </section>
      {editor&&<Editor key={editor.product?.id??'new'} product={editor.product} onClose={()=>setEditor(null)} onSaved={saved}/>}
      </div>
      {deleting&&<section className="confirm" aria-label="Confirm deletion"><div><h2>Delete {deleting.name}?</h2><p>This permanently removes the synthetic product from the catalog.</p>{deleteError&&<p className="error" role="alert">{deleteError}</p>}</div><div className="actions"><button className="secondary" disabled={deleteBusy} onClick={()=>setDeleting(null)}>Cancel</button><button className="danger" disabled={deleteBusy||!!deleteError} onClick={remove}>{deleteBusy?'Deleting…':'Delete product'}</button></div></section>}
      <footer>Lab environment · Synthetic retail data · Local access only</footer>
    </main>
  </>
}
createRoot(document.getElementById('root')!).render(<React.StrictMode><App/></React.StrictMode>);
