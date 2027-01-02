// The small Markdown of dashboard text widgets, read as the web reads it
// (web/src/lib/markdown.ts): headings, bold, italic, code, lists and http(s)
// links. Everything else stays the text it is.

sealed class Inline {
  const Inline();
}

class TextInline extends Inline {
  const TextInline(this.text, {this.code = false});
  final String text;
  final bool code;
}

class StyledInline extends Inline {
  const StyledInline(this.children, {this.bold = false, this.href});
  final List<Inline> children;

  /// Bold or, without a link, italic.
  final bool bold;
  final Uri? href;
}

enum BlockKind { heading, paragraph, code, bullets, numbers, rule }

class MarkdownBlock {
  const MarkdownBlock(
    this.kind, {
    this.level = 0,
    this.text = '',
    this.lines = const [],
  });
  final BlockKind kind;
  final int level;

  /// Of a code block.
  final String text;

  /// One for a heading or a paragraph, one per item of a list.
  final List<List<Inline>> lines;
}

final _escaped = RegExp(r'[\\`*_\[\]()#-]');
final _link = RegExp(r'\[([^\]]+)\]\(([^)\s]+)\)');
final _word = RegExp(r'\w');

/// Only whole http and https addresses become links.
Uri? _safe(String url) {
  final u = Uri.tryParse(url.trim());
  return u != null &&
          (u.scheme == 'https' || u.scheme == 'http') &&
          u.host.isNotEmpty
      ? u
      : null;
}

List<Inline> parseInline(String src, [int depth = 0]) {
  final out = <Inline>[];
  final text = StringBuffer();
  void flush() {
    if (text.isNotEmpty) out.add(TextInline(text.toString()));
    text.clear();
  }

  var i = 0;
  while (i < src.length) {
    final c = src[i];
    final next = i + 1 < src.length ? src[i + 1] : '';
    if (c == r'\' && next.isNotEmpty && _escaped.hasMatch(next)) {
      text.write(next);
      i += 2;
      continue;
    }
    if (c == '`') {
      final end = src.indexOf('`', i + 1);
      if (end > i + 1) {
        flush();
        out.add(TextInline(src.substring(i + 1, end), code: true));
        i = end + 1;
        continue;
      }
    }
    if (depth < 4 && (c == '*' || c == '_')) {
      if (next == c) {
        final end = src.indexOf(c + c, i + 2);
        if (end > i + 2) {
          flush();
          out.add(
            StyledInline(
              parseInline(src.substring(i + 2, end), depth + 1),
              bold: true,
            ),
          );
          i = end + 2;
          continue;
        }
      } else if (next != ' ' && next.isNotEmpty) {
        final end = src.indexOf(c, i + 1);
        // An underscore inside a word (snake_case) is no emphasis.
        final inWord = c == '_' && i > 0 && _word.hasMatch(src[i - 1]);
        if (end > i + 1 && src[end - 1] != ' ' && !inWord) {
          flush();
          out.add(
            StyledInline(parseInline(src.substring(i + 1, end), depth + 1)),
          );
          i = end + 1;
          continue;
        }
      }
    }
    if (c == '[') {
      final m = _link.matchAsPrefix(src, i);
      if (m != null) {
        flush();
        final inner = parseInline(m[1]!, depth + 1);
        final href = _safe(m[2]!);
        href == null
            ? out.addAll(inner)
            : out.add(StyledInline(inner, href: href));
        i = m.end;
        continue;
      }
    }
    text.write(c);
    i++;
  }
  flush();
  return out;
}

final _heading = RegExp(r'^(#{1,6})\s+(.*?)\s*#*\s*$');
final _bullet = RegExp(r'^\s*[-*+]\s+(.*)$');
final _number = RegExp(r'^\s*\d+[.)]\s+(.*)$');
final _fence = RegExp(r'^\s*(```|~~~)\s*[\w-]*\s*$');
final _rule = RegExp(r'^\s*([-*_])(\s*\1){2,}\s*$');

List<MarkdownBlock> parseMarkdown(String src) {
  final lines = src.replaceAll(RegExp(r'\r\n?'), '\n').split('\n');
  final out = <MarkdownBlock>[];
  final paragraph = <String>[];
  void flush() {
    if (paragraph.isEmpty) return;
    out.add(
      MarkdownBlock(
        BlockKind.paragraph,
        lines: [parseInline(paragraph.join(' '))],
      ),
    );
    paragraph.clear();
  }

  for (var i = 0; i < lines.length; i++) {
    final line = lines[i];
    final fence = _fence.firstMatch(line);
    if (fence != null) {
      flush();
      final body = <String>[];
      for (i++; i < lines.length && lines[i].trim() != fence[1]; i++) {
        body.add(lines[i]);
      }
      out.add(MarkdownBlock(BlockKind.code, text: body.join('\n')));
      continue;
    }
    if (line.trim().isEmpty) {
      flush();
      continue;
    }
    final heading = _heading.firstMatch(line);
    if (heading != null) {
      flush();
      out.add(
        MarkdownBlock(
          BlockKind.heading,
          level: heading[1]!.length,
          lines: [parseInline(heading[2]!)],
        ),
      );
      continue;
    }
    if (_rule.hasMatch(line)) {
      flush();
      out.add(const MarkdownBlock(BlockKind.rule));
      continue;
    }
    final item = _bullet.hasMatch(line)
        ? _bullet
        : (_number.hasMatch(line) ? _number : null);
    if (item != null) {
      flush();
      final items = <List<Inline>>[];
      var j = i;
      for (; j < lines.length; j++) {
        final m = item.firstMatch(lines[j]);
        if (m == null) break;
        items.add(parseInline(m[1]!));
      }
      out.add(
        MarkdownBlock(
          item == _bullet ? BlockKind.bullets : BlockKind.numbers,
          lines: items,
        ),
      );
      i = j - 1;
      continue;
    }
    paragraph.add(line.trim());
  }
  flush();
  return out;
}
