---
tags: [parity, fixtures, ci, testing, python, typescript, releases]
---

# A new parity fixture is absent from the SDKs' pinned checkout

The cross-language parity fixtures live in xcl (`bindings/libxcl/testdata/parity/`), but the two directions of CI read them from different xcl revisions:

- **The SDKs' own CI and release verification** (xcl-python, xcl-typescript) check out xcl at the tag in their `xcl-ref.txt`.
- **xcl's `bindings.yml`** runs each SDK's **`main`** suite against the **xcl PR head**, in smoke scope.

No suite enumerates fixtures: each names them explicitly and refuses one it has no types for (`run_python.py`, `test/parity/run.ts`). With `XCL_TEST_STRICT=1`, a missing fixture fails rather than skips.

So adding a fixture forces an order:

1. Land the SDK type definitions and tests for the fixture first. Those tests must **skip only while the fixture directory is absent** from the xcl checkout: a narrow `existsSync`/`pytest.skip`, not the strict skip helper. Otherwise every SDK PR fails against the pin.
2. Then merge the xcl fixture PR. Its bindings check now runs both SDKs' `main` suites against the fixture.
3. The fixture reaches each SDK's pinned checkout only with the next xcl release and engine bump. Until then the SDK's own CI skips it.

Adding the fixture to xcl first is harmless to xcl's bindings check (nothing enumerates it), but the SDK tests for it can't be merged until their checkout holds it.
