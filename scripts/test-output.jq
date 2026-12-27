# Keep test output on the console, not in the step summary. Only publish the
# test name and source location to annotations, never the terminal contents.
def location($event):
    ($event.Package | sub("^github.com/spance/intun/"; "")) as $dir
    | $event.Output
    | capture("^\\s*(?<file>[a-zA-Z0-9_]+\\.go):(?<line>[0-9]+):")
    | "file=\($dir)/\(.file),line=\(.line)";

# Output from tests in different packages may be interleaved.
foreach inputs as $e ({};
    ([$e.Package, $e.Test] | join(":")) as $key
    | if $e.Action == "output" or $e.Action == "build-output" then
        ($e.Output | stderr | empty),
        (if $e.Test and .[$key] == null then .[$key] = (location($e) // null) else . end)
      elif $e.Action == "fail" and $e.Test then
        ("::error \( .[$key] // "title=Go test" )::\($e.Package) \($e.Test)\n" | stderr | empty),
        del(.[$key])
      elif $e.Action == "pass" or $e.Action == "skip" then del(.[$key])
      else . end;
    if $e.Test and ($e.Package | endswith("/tests/e2e")) and ($e.Test | contains("/") | not)
        and ($e.Action == "pass" or $e.Action == "fail" or $e.Action == "skip") then
        "| \($e.Test) | \($e.Action) | \($e.Elapsed) |\n"
    else empty end)
