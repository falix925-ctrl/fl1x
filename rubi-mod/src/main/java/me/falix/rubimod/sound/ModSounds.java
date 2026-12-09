package me.falix.rubimod.sound;

import me.falix.rubimod.RubiMod;
import net.minecraft.core.Registry;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.resources.ResourceLocation;
import net.minecraft.sounds.SoundEvent;

public class ModSounds {

    public static final SoundEvent RESONANCE_SENSOR_RESONATE = register("block.resonance_sensor.resonate");
    public static final SoundEvent RUBY_CELL_DISCHARGE = register("block.ruby_cell.discharge");

    private static SoundEvent register(String name) {
        ResourceLocation id = ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, name);
        return Registry.register(BuiltInRegistries.SOUND_EVENT, id, SoundEvent.createVariableRangeEvent(id));
    }

    public static void registerModSounds() {
        RubiMod.LOGGER.info("Sonidos registrados - " + RubiMod.MOD_ID);
    }
}
