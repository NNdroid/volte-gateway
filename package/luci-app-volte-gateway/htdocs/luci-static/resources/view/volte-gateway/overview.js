'use strict';
'require view';
'require ui';
'require rpc';
'require poll';

var callStatus = rpc.declare({
	object: 'volte-gateway',
	method: 'status',
	expect: { }
});

return view.extend({
	load: function() {
		return callStatus().catch(function() {
			return null;
		});
	},

	render: function(data) {
		var body = E('div', { 'class': 'cbi-map' }, [
			E('h2', _('VoLTE Gateway')),
			E('p', { 'class': 'alert-message warning' },
				_('Initial development build. Voice functions remain disabled until modem, IMS, AT-port ownership and audio validation are complete.')),
			E('div', { 'class': 'cbi-section' }, [
				E('h3', _('System status')),
				E('pre', {}, data ? JSON.stringify(data, null, 2) :
					_('Backend RPC object is not installed or not responding.'))
			])
		]);

		poll.add(function() {
			return callStatus().then(function(next) {
				var pre = body.querySelector('pre');
				if (pre)
					pre.textContent = next ? JSON.stringify(next, null, 2) :
						_('Backend RPC object is not installed or not responding.');
			});
		}, 10);

		return body;
	},

	handleSaveApply: null,
	handleSave: null,
	handleReset: null
});
