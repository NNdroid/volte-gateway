include $(TOPDIR)/rules.mk

PKG_NAME:=asterisk-config-volte
PKG_VERSION:=0.1.0
PKG_RELEASE:=1

include $(INCLUDE_DIR)/package.mk

define Package/asterisk-config-volte
  SECTION:=net
  CATEGORY:=Network
  TITLE:=Asterisk configuration templates for VoLTE Gateway
  DEPENDS:=+asterisk
endef

define Package/asterisk-config-volte/install
	$(INSTALL_DIR) $(1)/etc/asterisk/volte-gateway
	$(INSTALL_DATA) ./files/README.disabled $(1)/etc/asterisk/volte-gateway/README.disabled
endef

$(eval $(call BuildPackage,asterisk-config-volte))
