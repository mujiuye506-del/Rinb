"""Linux PTY smoke test for the built-in shell with no PATH, Git or PowerShell."""
from pathlib import Path
import os
import tempfile
import pexpect

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    (root / '目录 1').mkdir()
    child = pexpect.spawn(str(Path('rinb').resolve()), ['mini'], cwd=tmp, encoding='utf-8',
                          env=dict(os.environ, PATH='', HOME=tmp, RINB_LANG='en'), timeout=5)
    child.expect_exact('Rinb Mini')
    child.expect_exact(' > ')
    for command, expected in [('ls', '目录 1/'), ('cd "目录 1"', '目录 1 > '),
                              ('rinb --version', 'Rinb 0.'), ('echo $HOME', '$HOME'),
                              ('cmd', 'Unknown command'), ('cd "oops', 'Unclosed quote')]:
        child.sendline(command)
        child.expect_exact(expected)
    child.sendline('exit')
    child.expect(pexpect.EOF)
    child.close()
    assert child.exitstatus == 0
    print('Mini without Git or PowerShell PASS')
