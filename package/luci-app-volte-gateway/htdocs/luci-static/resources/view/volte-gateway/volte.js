'use strict';
'require view';

return view.extend({
	render: function() {
		return E('div', { 'class': 'cbi-map' }, [
			E('h2', _('VoLTE / IMS')),
			E('p', {}, _('IMS registration diagnostics are not implemented yet.')),
			E('p', { 'class': 'alert-message warning' },
				_('Do not change MBN selection or firmware from the initial plugin build.'))
		]);
	}
});
