// Apply the declarations from top-level rules with this selector in source order.
export function topLevelStyle(css: string, selector: string): CSSStyleDeclaration {
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(css);
  const style = document.createElement("div").style;
  style.cssText = Array.from(sheet.cssRules)
    .filter((rule): rule is CSSStyleRule => rule instanceof CSSStyleRule)
    .filter((rule) => rule.selectorText.split(",").some((part) => part.trim() === selector))
    .map((rule) => rule.style.cssText)
    .join(" ");
  return style;
}
