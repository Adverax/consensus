| Mutant | Message (excerpt) | Detected |
|---|---|---|
| T1 evidencePropose -> evidence | row "evidence": the TLA+ file has no such name; row "evidencePropose" is missing | yes |
| T2 remove evidencePrecommit | row "evidencePrecommit" is missing | yes |
| T3 evidencePrevote kind action | row "evidencePrevote": want a variable row ... have kind "action" | yes |
| T4 add MessageProcessing row | row "MessageProcessing": no such name, remove the row; section has the text "MessageProcessing" | yes |
| T5 StartRound kind action | row "StartRound": want kind operator ... have kind "action" | yes |
| T6 StartRound lines 11-21 | row "StartRound": ... have lines "11-21" | yes |
| T7 OnTimeoutPropose lines 57-60 | row "OnTimeoutPropose": want lines 20-21, 57-60 ... have lines "57-60" | yes |
| T8 add "Nothing here is verified" | section has the text "Nothing here is verified" | yes |
| T9 Init kind operator | row "Init" (map line 175): kind operator is only for StartRound | yes |
| T10 Init kind other | row "Init": kind "other" (want variable, action or operator) | yes |
| T11 onTimeoutPropose -> nosuch | TestSpecMap_References: map line 186 identifier "Machine.nosuch" is not declared; TestSpecMap_TLA row "OnTimeoutPropose" | yes (both) |
| T12 delete StartRound row | row "StartRound" is missing | yes |
| T13 delete OnTimeoutPropose row | row "OnTimeoutPropose" is missing | yes |
| T14 remove startRound from OnTimeoutPropose cell | row "OnTimeoutPropose": want ... references ... | yes |
| T15 second reference in StartRound cell | row "StartRound": want ... the one reference ... | yes |
| T16 add "release gate" sentence | section has the text "release gate" | yes |
| T17 add MessageProcessing in a bullet | section has the text "MessageProcessing" | yes |
| Control | go test ./docs/ ok | pass |
