import {describe,it,expect,vi,afterEach} from 'vitest';
import {parsePrice,priceText,listProducts,APIError,deleteProduct} from './api';
afterEach(()=>vi.unstubAllGlobals());
describe('price conversion',()=>{
  it('converts exact decimal paise',()=>{expect(parsePrice('12.30')).toBe(1230);expect(parsePrice('0.01')).toBe(1);expect(parsePrice('0')).toBe(0);expect(parsePrice('1000000.00')).toBe(100000000);});
  it('rejects invalid input',()=>{for(const input of ['','-1','1.001','1e2','1000000.01','NaN'])expect(()=>parsePrice(input)).toThrow();});
  it('formats INR',()=>expect(priceText(12300)).toContain('123.00'));
});
describe('API adapter',()=>{
 it('encodes filters',async()=>{const fetchMock=vi.fn().mockResolvedValue(new Response(JSON.stringify({items:[],total:0,limit:10,offset:0})));vi.stubGlobal('fetch',fetchMock);await listProducts('A & B','Grocery',0,10);expect(fetchMock.mock.calls[0][0]).toContain('q=A+%26+B');});
 it('propagates error status and request ID',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response(JSON.stringify({error:{message:'stale',request_id:'abc'}}),{status:409})));await expect(deleteProduct(1,2)).rejects.toMatchObject({status:409,requestID:'abc'} satisfies Partial<APIError>);});
 it('handles no-content delete',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response(null,{status:204})));await expect(deleteProduct(1,2)).resolves.toBeUndefined();});
});
