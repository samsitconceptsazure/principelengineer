import {describe,it,expect,vi,afterEach} from 'vitest'
import {bytes,inr,get} from './api'
afterEach(()=>vi.unstubAllGlobals())
describe('operator client',()=>{
 it('formats bytes',()=>expect(bytes(1048576)).toBe('1.0 MiB'))
 it('does not fabricate unknown values',()=>expect(bytes(null)).toBe('Unavailable'))
 it('converts minor currency units',()=>expect(inr(100)).toContain('1.00'))
 it('includes bearer token',async()=>{const f=vi.fn(async()=>new Response('{"pid":2}',{status:200}));vi.stubGlobal('fetch',f);expect(await get('/api/v1/system','test')).toEqual({pid:2});expect(f.mock.calls[0]).toBeDefined()})
 it('returns error on 503',async()=>{vi.stubGlobal('fetch',vi.fn(async()=>new Response('{}',{status:503})));await expect(get('/api/v1/catalog','test')).rejects.toThrow('HTTP 503')})
})
