# Apply the specified RIB check to Djibouti

The independent specification records the spec writer's observation that globalcitizen/php-iban v5.03b
applies a RIB calculation to Djibouti. Djibouti's registered layout has a trailing two-digit national
key and is compatible with that calculation. The shared Djibouti fixtures check international
validation only. They provide no national-checksum comparison. The spec review located no publication
from a Djiboutian authority confirming the rule.

The optional national operations implement the calculation and worked example in section 4.5 of the
spec. The Go tests verify that example. International validation independently checks the registered
structure and international MOD 97-10 digits. A published statement from the national authority or a
black-box national result would provide additional evidence for this decision.
