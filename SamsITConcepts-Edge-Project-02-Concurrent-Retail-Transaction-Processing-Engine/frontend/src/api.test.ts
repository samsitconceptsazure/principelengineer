import {describe,it,expect,vi,afterEach} from 'vitest';
import {buildBatch,money,request,sendBatch,readTransactions} from './api';
afterEach(()=>vi.unstubAllGlobals());
describe('transaction inputs',()=>{
 it('creates stable unique replay keys',()=>{const d=buildBatch('POS-12345678','QA-RACE',' store-1 ','1','8');expect(d.length).toBe(8);expect(new Set(d.map(x=>x.key)).size).toBe(8);expect(d[0]).toMatchObject({key:'POS-12345678-001',quantity:1,store:'STORE-1'});expect(buildBatch('POS-12345678','QA-RACE','STORE-1','1','8')).toEqual(d);});
 it('rejects invalid limits',()=>{for(const [q,n] of [['0','1'],['1.5','1'],['1','101'],['-2','1'],['1','0']])expect(()=>buildBatch('POS-12345678','QA-RACE','S1',q,n)).toThrow();});
 it('formats INR from paise',()=>expect(money(125)).toContain('1.25'));
});
describe('API adapter',()=>{
 it('posts JSON batch',async()=>{const spy=vi.fn().mockResolvedValue(new Response('{"items":[]}'));vi.stubGlobal('fetch',spy);await sendBatch(buildBatch('POS-12345678','QA-RACE','S1','1','1'));expect(spy.mock.calls[0][1].method).toBe('POST');expect(JSON.parse(spy.mock.calls[0][1].body).items[0].sku).toBe('QA-RACE');});
 it('encodes filter',async()=>{const spy=vi.fn().mockResolvedValue(new Response('{"items":[]}'));vi.stubGlobal('fetch',spy);await readTransactions('rejected',20);expect(spy.mock.calls[0][0]).toContain('status=rejected&limit=20&offset=20');});
 it('reports retryable error and request ID',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response('{"error":{"message":"backlog full","request_id":"abc"}}',{status:429})));await expect(request('/api')).rejects.toMatchObject({status:429,requestID:'abc'});});
});
