'use strict';
'require view';

return view.extend({
	render: function() {
		return E('div', { 'class': 'cbi-map' }, [
			E('h2', _('Cellular modem')),
			E('p', {}, _('Modem discovery and port ownership diagnostics will be added here.')),
			E('p', { 'class': 'alert-message warning' },
				_('No AT commands are sent by this page. Do not assign a serial port until ModemManager ownership has been inspected.'))
		]);
	}
});
