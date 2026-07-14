# FreeSWITCH dialplan snippets for go-mrcp

## ASR

```xml
<extension name="gomrcp-asr">
  <condition field="destination_number" expression="^9196$">
    <action application="answer"/>
    <action application="play_and_detect_speech"
            data="ivr/ivr-say_name.wav detect:unimrcp:go-mrcp {start-input-timers=true,no-input-timeout=8000,recognition-timeout=8000}default"/>
    <action application="log" data="INFO ASR=${detect_speech_result}"/>
    <action application="hangup"/>
  </condition>
</extension>
```

## TTS

```xml
<extension name="gomrcp-tts">
  <condition field="destination_number" expression="^9197$">
    <action application="answer"/>
    <action application="set" data="tts_engine=unimrcp:go-mrcp"/>
    <action application="set" data="tts_voice=default"/>
    <action application="speak" data="Hello from go mrcp"/>
    <action application="hangup"/>
  </condition>
</extension>
```

Copy `mrcp_profiles/go-mrcp.xml` into FreeSWITCH `conf/mrcp_profiles/` and ensure `mod_unimrcp` is loaded.
