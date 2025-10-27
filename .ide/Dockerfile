FROM cnbcool/default-dev-env:latest

# 安装云原生开发所需的依赖
RUN curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.7/install.sh | bash \
    && echo 'export NVM_NODEJS_ORG_MIRROR=https://npmmirror.com/mirrors/node' >> ~/.zshrc \
	&& apt-get update && apt-get install -y bsdmainutils bison make \
	&& curl -o- https://raw.githubusercontent.com/moovweb/gvm/master/binscripts/gvm-installer | bash \
    && echo 'export GOPROXY=https://mirrors.cloud.tencent.com/go/,direct' >> ~/.zshrc

