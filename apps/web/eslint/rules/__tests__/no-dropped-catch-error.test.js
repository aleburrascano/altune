import { RuleTester } from 'eslint';
import { describe, it } from 'node:test';
import { parser as tsParser } from 'typescript-eslint';
import rule from '../no-dropped-catch-error.js';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const dropped = [{ messageId: 'dropped' }];

ruleTester.run('no-dropped-catch-error', rule, {
  valid: [
    { code: 'try { f(); } catch (error) { warn("failed", { error }); }' },
    { code: 'try { f(); } catch (error) { throw error; }' },
    { code: 'try { f(); } catch (cause) { throw new Error("x", { cause }); }' },
    { code: 'try { f(); } catch (error) { return fail(error); }' },
  ],
  invalid: [
    { code: 'try { f(); } catch { return null; }', errors: dropped },
    { code: 'try { f(); } catch (error) { return []; }', errors: dropped },
    { code: 'try { f(); } catch (_error) { cleanup(); }', errors: dropped },
    { code: 'try { f(); } catch {}', errors: dropped },
  ],
});
