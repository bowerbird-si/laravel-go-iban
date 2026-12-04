# Apply the observed RIB check to Djibouti

The shared black-box fixtures show that globalcitizen/php-iban v5.03b applies the RIB calculation to
Djibouti. Its registered layout has a trailing two-digit national key and is compatible with that
calculation. The spec review found no publication from a Djiboutian authority confirming the rule.

The port follows the observed behavior for the optional national checksum operations. International
IBAN validation uses the registered layout and international MOD 97-10 digits independently. Update
this record and the applicable fixtures if a Djiboutian authority publishes or confirms the rule.
