const CLICK_HANDLERS = new Set(['onClick', 'onClickCapture', 'onAuxClick', 'onDoubleClick']);

const BUTTON_INPUT_TYPES = new Set(['button', 'submit', 'reset', 'image']);

function attributeNamed(element, name) {
  return element.attributes.find(
    (attribute) =>
      attribute.type === 'JSXAttribute' &&
      attribute.name.type === 'JSXIdentifier' &&
      attribute.name.name === name,
  );
}

function isButtonInput(element) {
  const type = attributeNamed(element, 'type')?.value;
  return (
    type?.type === 'Literal' && typeof type.value === 'string' && BUTTON_INPUT_TYPES.has(type.value)
  );
}

function hostTag(element) {
  return element.name.type === 'JSXIdentifier' ? element.name.name : null;
}

export default {
  meta: {
    type: 'problem',
    messages: {
      rawButton:
        'A raw <{{tag}}> is not counted: draw the control with ActionButton, ActionLink or SubmitButton from @shared/actions, and declare its action in spec/features (see apps/web/src/shared/actions/README.md).',
      rawClick:
        '`{{name}}` outside @shared/actions is not counted: draw the control with ActionButton or ActionLink and pass `action`, or use usePerformAction (see apps/web/src/shared/actions/README.md).',
    },
    schema: [],
  },
  create(context) {
    return {
      JSXOpeningElement(node) {
        const tag = hostTag(node);
        if (tag === 'button' || (tag === 'input' && isButtonInput(node))) {
          context.report({ node, messageId: 'rawButton', data: { tag } });
        }
      },
      JSXAttribute(node) {
        if (node.name.type === 'JSXIdentifier' && CLICK_HANDLERS.has(node.name.name)) {
          context.report({ node, messageId: 'rawClick', data: { name: node.name.name } });
        }
      },
    };
  },
};
