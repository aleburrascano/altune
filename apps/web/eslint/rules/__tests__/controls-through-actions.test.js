import { describe, it } from 'node:test';
import { RuleTester } from 'eslint';
import { parser as tsParser } from 'typescript-eslint';
import rule from '../controls-through-actions.js';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({
  languageOptions: { parser: tsParser, parserOptions: { ecmaFeatures: { jsx: true } } },
});

const rawButton = [{ messageId: 'rawButton' }];
const rawClick = [{ messageId: 'rawClick' }];

ruleTester.run('controls-through-actions', rule, {
  valid: [
    { code: 'const view = <ActionButton action="a.b" onAct={go}>Go</ActionButton>;' },
    { code: 'const view = <ActionLink action="a.b" to="/x">Go</ActionLink>;' },
    { code: 'const view = <SubmitButton disabled={busy}>Save</SubmitButton>;' },
    { code: 'const view = <Button>Looks like one</Button>;' },
    { code: 'const view = <input type="text" value={text} onChange={change} />;' },
    { code: 'const view = <input type="checkbox" checked={on} onChange={toggle} />;' },
    { code: 'const view = <a href="https://example.com">Out</a>;' },
    { code: 'const view = <div onKeyDown={key} onMouseDown={down} />;' },
    { code: 'const view = <form onSubmit={submit} />;' },
    { code: 'const text = "<button onClick>";' },
  ],
  invalid: [
    { code: 'const view = <button type="button">Go</button>;', errors: rawButton },
    { code: 'const view = <button />;', errors: rawButton },
    { code: 'const view = <input type="submit" value="Go" />;', errors: rawButton },
    { code: 'const view = <input type="button" />;', errors: rawButton },
    { code: 'const view = <div onClick={go} />;', errors: rawClick },
    { code: 'const view = <Row onClick={go} />;', errors: rawClick },
    { code: 'const view = <div onClickCapture={go} />;', errors: rawClick },
    { code: 'const view = <li onDoubleClick={go} />;', errors: rawClick },
    {
      code: 'const view = <button type="button" onClick={go}>Go</button>;',
      errors: [{ messageId: 'rawButton' }, { messageId: 'rawClick' }],
    },
  ],
});
