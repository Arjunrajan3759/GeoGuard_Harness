"""Check local documentation links, GitHub heading anchors, SVG and README claims.

No network requests or third-party parsers. Fenced/inline code is not treated as
links. Supports inline/reference Markdown links, HTML href/src/srcset and explicit
HTML IDs, with percent-decoded paths and GitHub-style duplicate heading suffixes.
"""
import argparse
from collections import Counter
import html
from html.parser import HTMLParser
from pathlib import Path
import re
import unicodedata
from urllib.parse import unquote, urlsplit
import xml.etree.ElementTree as ET


def visible_lines(text):
    fence = None
    for line in text.splitlines():
        marker = re.match(r"^ {0,3}(`{3,}|~{3,})(.*)$", line)
        if marker:
            token, tail = marker.groups()
            if fence is None:
                fence = token
            elif token[0] == fence[0] and len(token) >= len(fence) and not tail.strip():
                fence = None
            yield ""
        else:
            yield "" if fence else line


def slug(text):
    text = html.unescape(re.sub(r"<[^>]*>", "", text)).lower()
    return "".join(c for c in text if c.isalnum() or c in " _-" or
                   unicodedata.category(c).startswith("M")).replace(" ", "-")


class Markup(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.links, self.ids = [], set()

    def handle_starttag(self, tag, attributes):
        for name, value in attributes:
            if not value:
                continue
            if name in {"href", "src"}:
                self.links.append(value)
            elif name == "srcset":
                self.links.extend(item.strip().split()[0] for item in value.split(",") if item.strip())
            elif name == "id" or (tag == "a" and name == "name"):
                self.ids.add(value)


def heading_ids(text):
    lines = list(visible_lines(text))
    ids, counts = set(), Counter()
    for index, line in enumerate(lines):
        heading = re.match(r"^ {0,3}#{1,6}\s+(.*?)\s*#*\s*$", line)
        title = heading.group(1) if heading else None
        if index and re.fullmatch(r" {0,3}(?:=+|-+)\s*", line) and lines[index - 1].strip():
            title = lines[index - 1].strip()
        if title is not None:
            base = slug(title)
            candidate = base
            while candidate in ids:
                counts[base] += 1
                candidate = f"{base}-{counts[base]}"
            ids.add(candidate)
    markup = Markup()
    markup.feed("\n".join(lines))
    return ids | markup.ids


def destination(value):
    value = value.strip()
    if value.startswith("<") and ">" in value:
        return value[1:value.index(">")]
    return re.split(r"\s", value, maxsplit=1)[0] if value else ""


def link_targets(text):
    text = "\n".join(visible_lines(text))
    text = re.sub(r"(`+).*?\1", "", text)
    markup = Markup()
    markup.feed(text)
    targets = list(markup.links)
    for match in re.finditer(r"\]\(", text):
        start, depth, escaped, angle = match.end(), 1, False, False
        for end in range(start, len(text)):
            char = text[end]
            if escaped:
                escaped = False
                continue
            if char == "\\":
                escaped = True
            elif char == "<" and end == start:
                angle = True
            elif char == ">" and angle:
                angle = False
            elif not angle:
                depth += (char == "(") - (char == ")")
                if depth == 0:
                    targets.append(destination(text[start:end]))
                    break
    # Reference definitions supply the destination for full/collapsed/shortcut uses.
    for match in re.finditer(r"^ {0,3}\[[^\]]+\]:\s*(.+)$", text, re.MULTILINE):
        targets.append(destination(match.group(1)))
    return targets


def logo_errors(path):
    if not path.is_file():
        return ["assets/logo.svg: missing logo"]
    try:
        data = path.read_text(encoding="utf-8")
        root = ET.fromstring(data)
    except (OSError, UnicodeError, ET.ParseError) as error:
        return [f"assets/logo.svg: malformed XML ({error})"]
    errors = []
    local = lambda tag: tag.rsplit("}", 1)[-1].lower()
    if root.tag != "{http://www.w3.org/2000/svg}svg":
        errors.append("assets/logo.svg: expected an SVG namespace/root")
    if [local(node.tag) for node in list(root)[:2]] != ["title", "desc"]:
        errors.append("assets/logo.svg: title and desc must be the first children")
    if re.search(r"<!DOCTYPE|<!ENTITY|@import", data, re.IGNORECASE):
        errors.append("assets/logo.svg: external declarations/imports are forbidden")
    for node in root.iter():
        if local(node.tag) in {"script", "foreignobject"}:
            errors.append("assets/logo.svg: executable/foreign content is forbidden")
        for key, value in node.attrib.items():
            key = local(key)
            if key.startswith("on") or (key in {"href", "src"} and not value.startswith("#")):
                errors.append("assets/logo.svg: event handlers/external references are forbidden")
    for value in re.findall(r"url\((.*?)\)", data, re.IGNORECASE):
        if not value.strip(" \"'").startswith("#"):
            errors.append("assets/logo.svg: external CSS URLs are forbidden")
    return errors


def claim_errors(text):
    errors, limitations, warning = [], False, False
    for number, line in enumerate(text.splitlines(), 1):
        heading = re.match(r"^#{1,2}\s+(.+)$", line)
        if heading:
            limitations = "limitation" in heading.group(1).lower()
        if "[!WARNING]" in line.upper() and line.lstrip().startswith(">"):
            warning = True
        elif not line.lstrip().startswith(">"):
            warning = False
        lower = line.lower()
        guarantee = "**Failed or rejected tool calls never carry a robot command.**"
        emphasis = line.replace(guarantee, "")
        if not warning and ("**" in emphasis or re.search(r"<strong\b", emphasis, re.IGNORECASE)):
            errors.append(f"README.md:{number}: bold is reserved for the warning and failed-call guarantee")
        if "production-ready" in lower or re.search(r"\bguaranteed\b", lower):
            errors.append(f"README.md:{number}: forbidden claim")
        if "safety system" in lower and not (limitations or warning):
            errors.append(f"README.md:{number}: safety-system wording outside limitations/warning")
    return errors


def check(root):
    root = Path(root).resolve()
    errors = logo_errors(root / "assets/logo.svg")
    readme = root / "README.md"
    if not readme.is_file():
        return errors + ["README.md: missing file"]
    errors.extend(claim_errors(readme.read_text(encoding="utf-8")))
    anchors = {}
    contributing = root / "CONTRIBUTING.md"
    sources = [readme, *([contributing] if contributing.is_file() else []),
               *sorted((root / "docs").glob("*.md"))]
    for source in sources:
        for target in link_targets(source.read_text(encoding="utf-8")):
            try:
                url = urlsplit(html.unescape(target))
                if url.scheme or url.netloc:
                    continue
                path = unquote(url.path)
                resolved = ((root / path.lstrip("/")) if path.startswith("/") else
                            (source.parent / path) if path else source).resolve()
                label = source.relative_to(root).as_posix()
                if not resolved.is_relative_to(root):
                    errors.append(f"{label}: link escapes repository: {target}")
                elif not resolved.exists():
                    errors.append(f"{label}: missing relative destination: {target}")
                elif url.fragment:
                    if resolved.is_dir():
                        resolved = resolved / "README.md"
                    if not resolved.is_file():
                        errors.append(f"{label}: no heading document for: {target}")
                        continue
                    if resolved not in anchors:
                        anchors[resolved] = heading_ids(resolved.read_text(encoding="utf-8"))
                    if unquote(url.fragment) not in anchors[resolved]:
                        errors.append(f"{label}: missing anchor: {target}")
            except (OSError, UnicodeError, ValueError) as error:
                errors.append(f"{source.name}: invalid link {target!r}: {error}")
    return errors


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", nargs="?", type=Path, default=Path(__file__).resolve().parent.parent)
    errors = check(parser.parse_args().root)
    if errors:
        parser.exit(1, "\n".join(errors) + "\n")
    print("README/docs links, anchors, logo XML and README claims passed")


if __name__ == "__main__":
    main()
