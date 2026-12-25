# chan_quectel integration placeholder

No driver source is vendored in this initial scaffold. Upstream chan_quectel compatibility
with EC20C and shared ModemManager operation is not assumed. Before packaging, pin an
audited upstream commit, review its port discovery/reset/URC behavior, and add EC20-specific
tests. Never ship an unpinned upstream checkout in a reproducible firmware build.
