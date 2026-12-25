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

function decodeStatus(reply) {
	if (!reply)
		return null;

	if (reply.snapshot) {
		try {
			return JSON.parse(reply.snapshot);
		}
		catch (e) {
			return { error: _('Backend returned invalid status JSON') };
		}
	}

	return reply;
}

function renderStatus(reply) {
	var data = decodeStatus(reply);
	if (!data)
		return _('Backend status is not available.');

	return JSON.stringify(data, null, 2);
}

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
				_('Read-only hardware discovery. Voice functions remain disabled until modem, IMS, AT-port ownership and audio validation are complete.')),
			E('div', { 'class': 'cbi-section' }, [
				E('h3', _('System status')),
				E('pre', {}, renderStatus(data))
			])
		]);

		poll.add(function() {
			return callStatus().then(function(next) {
				var pre = body.querySelector('pre');
				if (pre)
					pre.textContent = renderStatus(next);
			}).catch(function() {
				var pre = body.querySelector('pre');
				if (pre)
					pre.textContent = _('Backend status is not available.');
			});
		}, 10);

		return body;
	},

	handleSaveApply: null,
	handleSave: null,
	handleReset: null
});
